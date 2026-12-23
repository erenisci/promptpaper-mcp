package vision

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// ONNX Runtime's C API is a table of functions; these are the places of the
// ones used here. The table only ever grows at its end, so they hold for
// every version from apiVersion on.
const (
	apiVersion = 17

	fnGetErrorMessage    = 2
	fnCreateEnv          = 3
	fnCreateSession      = 7
	fnRun                = 9
	fnCreateOptions      = 10
	fnSetThreads         = 24
	fnCreateTensor       = 49
	fnGetTensorData      = 51
	fnGetDimensionsCount = 61
	fnGetDimensions      = 62
	fnGetShape           = 65
	fnCreateCPUMemory    = 69
	fnReleaseStatus      = 93
	fnReleaseSession     = 95
	fnReleaseValue       = 96
	fnReleaseShape       = 99
	fnReleaseOptions     = 100
	fnCount              = 101

	floatTensor = 1
)

type ortRuntime struct {
	fn     *[fnCount]uintptr
	env    uintptr
	memory uintptr
}

var (
	rtMu sync.Mutex
	rt   *ortRuntime
)

func loadRuntime(dir string) (*ortRuntime, error) {
	rtMu.Lock()
	defer rtMu.Unlock()
	if rt != nil {
		return rt, nil
	}
	const file = "onnxruntime.dll"
	if err := verify(dir, file); err != nil {
		return nil, err
	}
	// by its full path: Windows ships an older library of the same name
	dll, err := syscall.LoadDLL(filepath.Join(dir, file))
	if err != nil {
		return nil, fmt.Errorf("%s does not load (it needs Microsoft's Visual C++ runtime, https://aka.ms/vs/17/release/vc_redist.x64.exe): %w", file, err)
	}
	proc, err := dll.FindProc("OrtGetApiBase")
	if err != nil {
		return nil, err
	}
	base, _, _ := proc.Call()
	if base == 0 {
		return nil, errors.New("ONNX Runtime did not start")
	}
	api, _, _ := syscall.SyscallN(*(*uintptr)(pointer(base)), apiVersion)
	if api == 0 {
		return nil, errors.New("this ONNX Runtime is too old")
	}
	r := &ortRuntime{fn: (*[fnCount]uintptr)(pointer(api))}
	name := []byte("promptpaper\x00")
	const errorsOnly = 3
	if err := r.call(fnCreateEnv, errorsOnly, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&r.env))); err != nil {
		return nil, err
	}
	const arena, defaultMemory = 1, 0
	if err := r.call(fnCreateCPUMemory, arena, defaultMemory, uintptr(unsafe.Pointer(&r.memory))); err != nil {
		return nil, err
	}
	rt = r
	return rt, nil
}

// pointer turns an address the library gave us into a pointer. The memory is
// the library's, so Go's garbage collector has no part in it.
func pointer(addr uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&addr)) }

// call runs one API function and turns its status into an error.
//
//go:uintptrescapes
func (r *ortRuntime) call(fn int, args ...uintptr) error {
	status, _, _ := syscall.SyscallN(r.fn[fn], args...)
	if status == 0 {
		return nil
	}
	msg, _, _ := syscall.SyscallN(r.fn[fnGetErrorMessage], status)
	text := cString(msg)
	syscall.SyscallN(r.fn[fnReleaseStatus], status)
	return errors.New("ONNX Runtime: " + text)
}

func cString(addr uintptr) string {
	if addr == 0 {
		return "unknown error"
	}
	p := (*[1 << 16]byte)(pointer(addr))
	n := 0
	for n < len(p) && p[n] != 0 {
		n++
	}
	return string(p[:n])
}

type session struct {
	rt     *ortRuntime
	handle uintptr
}

func openSession(dir, file string) (*session, error) {
	full := filepath.Join(dir, file)
	if _, err := os.Stat(full); err != nil {
		return nil, ErrNotInstalled
	}
	r, err := loadRuntime(dir)
	if err != nil {
		return nil, err
	}
	var opts uintptr
	if err := r.call(fnCreateOptions, uintptr(unsafe.Pointer(&opts))); err != nil {
		return nil, err
	}
	defer syscall.SyscallN(r.fn[fnReleaseOptions], opts)
	// leave a few cores for the user
	if err := r.call(fnSetThreads, opts, uintptr(max(1, runtime.NumCPU()/2))); err != nil {
		return nil, err
	}
	name, err := syscall.UTF16PtrFromString(full)
	if err != nil {
		return nil, err
	}
	s := &session{rt: r}
	if err := r.call(fnCreateSession, r.env, uintptr(unsafe.Pointer(name)), opts, uintptr(unsafe.Pointer(&s.handle))); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *session) close() {
	if s != nil && s.handle != 0 {
		syscall.SyscallN(s.rt.fn[fnReleaseSession], s.handle)
		s.handle = 0
	}
}

// run feeds the tensors in and returns copies of the named outputs.
func (s *session) run(in []tensor, outputs []string) ([]tensor, error) {
	var pin runtime.Pinner // the library keeps these addresses until Run is over
	defer pin.Unpin()
	r := s.rt
	values, names := make([]uintptr, len(in)), make([]*byte, len(in))
	defer func() {
		for _, v := range values {
			if v != 0 {
				syscall.SyscallN(r.fn[fnReleaseValue], v)
			}
		}
	}()
	for i, t := range in {
		if len(t.data) == 0 || len(t.shape) == 0 {
			return nil, fmt.Errorf("input %s is empty", t.name)
		}
		pin.Pin(&t.data[0])
		names[i] = cName(t.name)
		pin.Pin(names[i])
		if err := r.call(fnCreateTensor, r.memory, uintptr(unsafe.Pointer(&t.data[0])), uintptr(len(t.data)*4),
			uintptr(unsafe.Pointer(&t.shape[0])), uintptr(len(t.shape)), floatTensor, uintptr(unsafe.Pointer(&values[i]))); err != nil {
			return nil, err
		}
	}
	outNames, outs := make([]*byte, len(outputs)), make([]uintptr, len(outputs))
	for i, n := range outputs {
		outNames[i] = cName(n)
		pin.Pin(outNames[i])
	}
	defer func() {
		for _, v := range outs {
			if v != 0 {
				syscall.SyscallN(r.fn[fnReleaseValue], v)
			}
		}
	}()
	if err := r.call(fnRun, s.handle, 0, uintptr(unsafe.Pointer(&names[0])), uintptr(unsafe.Pointer(&values[0])), uintptr(len(in)),
		uintptr(unsafe.Pointer(&outNames[0])), uintptr(len(outputs)), uintptr(unsafe.Pointer(&outs[0]))); err != nil {
		return nil, err
	}
	res := make([]tensor, len(outs))
	for i, v := range outs {
		t, err := r.read(v)
		if err != nil {
			return nil, err
		}
		t.name = outputs[i]
		res[i] = t
	}
	return res, nil
}

func (r *ortRuntime) read(value uintptr) (tensor, error) {
	var t tensor
	var info, dims, data uintptr
	if err := r.call(fnGetShape, value, uintptr(unsafe.Pointer(&info))); err != nil {
		return t, err
	}
	defer syscall.SyscallN(r.fn[fnReleaseShape], info)
	if err := r.call(fnGetDimensionsCount, info, uintptr(unsafe.Pointer(&dims))); err != nil {
		return t, err
	}
	if dims == 0 || dims > 8 {
		return t, fmt.Errorf("unexpected output with %d dimensions", dims)
	}
	t.shape = make([]int64, dims)
	if err := r.call(fnGetDimensions, info, uintptr(unsafe.Pointer(&t.shape[0])), dims); err != nil {
		return t, err
	}
	n := int64(1)
	for _, d := range t.shape {
		if d <= 0 || n > 1<<28/d {
			return t, fmt.Errorf("unexpected output shape %v", t.shape)
		}
		n *= d
	}
	if err := r.call(fnGetTensorData, value, uintptr(unsafe.Pointer(&data))); err != nil {
		return t, err
	}
	t.data = append([]float32(nil), unsafe.Slice((*float32)(pointer(data)), n)...)
	return t, nil
}

func cName(s string) *byte {
	b := append([]byte(s), 0)
	return &b[0]
}
