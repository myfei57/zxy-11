package verifycase

import (
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/object"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
	"objectstore/internal/version"
)

func TestVersionListFiltersByGeneration(t *testing.T) {
	state := store.NewState(t.TempDir())
	tn, err := tenant.Create(state, "team-a", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bucket.Create(state, tn.ID, "docs")
	if err != nil {
		t.Fatal(err)
	}
	oldGen := b.Generation
	o1, err := object.Register(state, b.ID, "a.txt", 100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := version.Add(state, o1.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := bucket.Delete(state, b.ID); err != nil {
		t.Fatal(err)
	}
	b2, err := bucket.Recreate(state, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b2.Generation <= oldGen {
		t.Fatalf("recreate did not advance generation: %d -> %d", oldGen, b2.Generation)
	}
	o2, err := object.Register(state, b2.ID, "b.txt", 200)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := version.Add(state, o2.ID, 1); err != nil {
		t.Fatal(err)
	}
	for _, v := range version.ListForBucket(state, b2.ID) {
		if v.ObjectID == o1.ID {
			t.Fatal("version list contains a record from the previous bucket generation")
		}
	}
}
