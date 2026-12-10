//go:build !windows

package capture

import (
	"context"
	"image"
)

// Window is not available outside Windows.
func Window(ctx context.Context, opts Options) (*image.RGBA, *image.RGBA, error) {
	return nil, nil, ErrUnsupported
}

// IsOpen always reports false outside Windows.
func IsOpen(title string) bool { return false }

// Close does nothing outside Windows.
func Close(title string) bool { return false }
