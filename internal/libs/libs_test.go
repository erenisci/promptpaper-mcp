package libs

import (
	"strings"
	"testing"
)

// Every library in libs.json must be fully present in dist/, so a fresh
// build never ships a library that cannot be installed.
func TestAllLibrariesComplete(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no libraries")
	}
	for _, l := range all {
		if l.Version == "" || l.License == "" || l.Usage == "" {
			t.Errorf("%s: version, license and usage are required", l.Name)
		}
		files, err := l.ProjectFiles()
		if err != nil {
			t.Fatalf("%s: %v", l.Name, err)
		}
		hasLicense := false
		for rel, data := range files {
			if !strings.HasPrefix(rel, "lib/"+l.Name+"/") {
				t.Errorf("%s: %s is outside lib/%s", l.Name, rel, l.Name)
			}
			if len(data) == 0 {
				t.Errorf("%s: %s is empty", l.Name, rel)
			}
			hasLicense = hasLicense || strings.Contains(strings.ToLower(rel), "license")
		}
		if !hasLicense {
			t.Errorf("%s: no license file is shipped with the library", l.Name)
		}
	}
}

func TestGet(t *testing.T) {
	if l, err := Get("P5"); err != nil || l.Name != "p5" {
		t.Fatalf("Get(P5) = %v, %v", l, err)
	}
	if _, err := Get("jquery"); err == nil || !strings.Contains(err.Error(), "available") {
		t.Fatalf("unknown library error should list the available ones: %v", err)
	}
}
