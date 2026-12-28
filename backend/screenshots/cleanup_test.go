package screenshots

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteAllOnlyRemovesTarkovScreenshots(t *testing.T) {
	dir := t.TempDir()
	kept := []string{"holiday.png", "2026-12-28[14-05] notes.txt", "Screenshot_2026-12-28.png"}
	removed := []string{"2026-12-28[14-05]_1.0, 2.0, 3.0_0.0, 0.7, 0.0, 0.7_14.25 (0).png", "2026-12-28[14-06] (0).png"}

	for _, name := range append(append([]string{}, kept...), removed...) {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	nested := filepath.Join(dir, "2026-12-28[14-07] folder.png")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}

	if got := DeleteAll(dir); got != len(removed) {
		t.Fatalf("deleted %d, want %d", got, len(removed))
	}

	for _, name := range kept {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%q should have been kept", name)
		}
	}
	if _, err := os.Stat(nested); err != nil {
		t.Error("folder should have been kept")
	}
}
