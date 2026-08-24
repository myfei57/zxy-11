package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/object"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
)

func TestBucketDeleteWaitsForPurgeDurable(t *testing.T) {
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
	// Block the purge record write so purging the object must fail.
	if err := os.MkdirAll(filepath.Join(dir, "purges", o.ID+".json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := bucket.Delete(state, b.ID); err == nil {
		t.Fatal("expected bucket delete to fail while the purge write is blocked")
	}
	after, _ := state.Bucket(b.ID)
	if after.Status != store.BucketActive {
		t.Fatalf("bucket status %s, want active (not deleting) after failed purge", after.Status)
	}
}
