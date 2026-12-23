//go:build !windows

package vision

import "errors"

type session struct{}

func openSession(dir, file string) (*session, error) {
	return nil, errors.New("the picture tools run on Windows only")
}

func (s *session) run(in []tensor, outputs []string) ([]tensor, error) {
	return nil, errors.New("the picture tools run on Windows only")
}

func (s *session) close() {}
