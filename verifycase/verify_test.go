package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/lifecycle"
	"objectstore/internal/object"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
)

func TestLifecycleMarksArchivedAfterMigration(t *testing.T) {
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
	// Block the archive migration write so archiving must fail.
	if err := os.MkdirAll(filepath.Join(dir, "archive", o.ID+".json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := lifecycle.Archive(state, o.ID); err == nil {
		t.Fatal("expected archive to fail while the migration write is blocked")
	}
	after, _ := state.Object(o.ID)
	if after.Status != store.ObjectActive {
		t.Fatalf("object status %s, want active after failed archive", after.Status)
	}
}
