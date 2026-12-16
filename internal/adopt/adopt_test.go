// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package adopt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMount(t *testing.T) {
	dir := t.TempDir()
	plain, err := Mount(dir)
	if err != nil || !strings.Contains(strings.Join(plain, " "), "readonly") {
		t.Fatal(plain, err)
	}
	refs := filepath.Join(dir, ".references")
	if err = os.Mkdir(refs, 0o700); err != nil {
		t.Fatal(err)
	}
	masked, err := Mount(dir)
	if err != nil || !strings.Contains(strings.Join(masked, " "), "--tmpfs=/src/.references:ro") {
		t.Fatal(masked, err)
	}
	if err = os.Remove(refs); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(dir, refs); err != nil {
		t.Fatal(err)
	}
	if _, err = Mount(dir); err == nil {
		t.Fatal("accepted symlink")
	}
	for _, bad := range []string{".", "/tmp/dir,other", "/tmp/dir:/evil"} {
		if _, err = Mount(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
