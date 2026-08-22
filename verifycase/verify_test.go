package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/object"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
	"objectstore/internal/version"
)

func TestRestoreClearsTombstoneBeforePublish(t *testing.T) {
	dir := t.TempDir()
	state := store.NewState(dir)
	tn, err := tenant.Create(state, "team-a", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bucket.Create(state, tn.ID, "docs")
	if err != nil {
		t.Fatal(err)
	}
	o, err := object.Register(state, b.ID, "a.txt", 100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := version.Add(state, o.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := version.MarkDeleted(state, o.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := object.Delete(state, o.ID); err != nil {
		t.Fatal(err)
	}
	// Block the version write so removing the delete marker must fail.
	versionFile := filepath.Join(dir, "versions", o.ID+"-1.json")
	if err := os.RemoveAll(versionFile); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(versionFile, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := version.Restore(state, o.ID, 1); err == nil {
		t.Fatal("expected restore to fail while the marker removal is blocked")
	}
	oAfter, _ := state.Object(o.ID)
	if oAfter.Status != store.ObjectDeleted {
		t.Fatalf("object status %s, want deleted (not published) after failed restore", oAfter.Status)
	}
}
