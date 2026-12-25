package we

import (
	"path/filepath"
	"testing"
)

func TestUserRegistry(t *testing.T) {
	const folders = `Software\Microsoft\Windows\CurrentVersion\Explorer\Shell Folders`
	if got := userRegistry(folders, "Desktop"); !filepath.IsAbs(got) {
		t.Errorf("desktop folder = %q, want a full path", got)
	}
	if got := userRegistry(folders, "no such value"); got != "" {
		t.Errorf("missing value = %q", got)
	}
	if got := userRegistry(`Software\no such key`, "x"); got != "" {
		t.Errorf("missing key = %q", got)
	}
}
