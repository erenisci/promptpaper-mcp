package vision

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// A download that was cut off goes on where it stopped, and a file that does
// not match its checksum is never used.
func TestFetchInPartsGoesOn(t *testing.T) {
	size, once := partBytes, partsAtOne
	defer func() { partBytes, partsAtOne = size, once }()
	partBytes, partsAtOne = 1000, 2

	data := make([]byte, 9500)
	rand.New(rand.NewSource(1)).Read(data)
	sum := sha256.Sum256(data)
	var mu sync.Mutex
	asked := map[string]int{}
	ctx, stop := context.WithCancel(context.Background())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.Header.Get("Range")]++
		cut := len(asked) > 5 && ctx.Err() == nil
		mu.Unlock()
		if cut {
			stop() // the program is closed in the middle
			return
		}
		http.ServeContent(w, r, "model", time.Time{}, bytes.NewReader(data))
	}))
	defer server.Close()

	dir := t.TempDir()
	tool := Tool{File: "model.bin", URL: server.URL, Bytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	if err := fetchInParts(ctx, tool, dir); err == nil {
		t.Fatal("the first download was not cut off")
	}
	if _, err := os.Stat(filepath.Join(dir, tool.File)); err == nil {
		t.Fatal("half a file is in place")
	}
	mu.Lock()
	before := 0
	for range asked {
		before++
	}
	asked = map[string]int{}
	mu.Unlock()
	if err := fetchInParts(context.Background(), tool, dir); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, tool.File)); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("the file is not what was sent: %v", err)
	}
	if len(asked) > 7 {
		t.Errorf("%d of 10 parts were fetched again after %d had been asked for", len(asked), before)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "unfinished-*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}

	wrong := tool
	wrong.File, wrong.SHA256 = "wrong.bin", hex.EncodeToString(make([]byte, 32))
	if err := fetchInParts(context.Background(), wrong, dir); err == nil {
		t.Error("a file with another checksum was accepted")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*wrong*")); len(left) > 0 {
		t.Errorf("a wrong file is in place: %v", left)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "unfinished-*")); len(left) > 0 {
		t.Errorf("a wrong file was kept: %v", left)
	}
}

// A connection that breaks once does not stop the whole download.
func TestInstallTriesAgain(t *testing.T) {
	defer func(p time.Duration) { pause = p }(pause)
	pause = time.Millisecond
	data := []byte("a small model")
	sum := sha256.Sum256(data)
	calls, broken := 0, 1
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls <= broken {
			panic(http.ErrAbortHandler)
		}
		w.Write(data)
	}))
	defer server.Close()
	dir := t.TempDir()
	t.Setenv("PROMPTPAPER_TOOLS", dir)
	tool := Tool{File: "small.bin", URL: server.URL, Bytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	if err := install(context.Background(), []Tool{tool}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, tool.File)); !bytes.Equal(got, data) {
		t.Errorf("got %q", got)
	}
	os.Remove(filepath.Join(dir, tool.File))
	calls, broken = 0, 100
	if err := install(context.Background(), []Tool{tool}); err == nil || calls < tries {
		t.Errorf("gave up after %d calls with %v", calls, err)
	}
}

// A large file comes in parts; a part that fails is asked for again, and a
// file that is not the pinned one is thrown away.
func TestFetchInParts(t *testing.T) {
	data := make([]byte, partBytes+12345)
	for i := range data {
		data[i] = byte(i * 7)
	}
	failed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=0-") && !failed {
			failed = true
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(string(data)))
	}))
	defer srv.Close()
	sum := sha256.Sum256(data)
	tool := Tool{File: "big", URL: srv.URL, Bytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	dir := t.TempDir()
	if err := fetchInParts(t.Context(), tool, dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "big"))
	if err != nil || string(got) != string(data) {
		t.Fatalf("got %d bytes, %v", len(got), err)
	}
	tool.File, tool.SHA256 = "other", strings.Repeat("0", 64)
	if err := fetchInParts(t.Context(), tool, dir); err == nil {
		t.Error("a file that does not match must be refused")
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("%d files are left", len(left))
	}
}
