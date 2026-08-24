package verifycase

import (
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/chunk"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
	"objectstore/internal/upload"
)

func TestMultipartCompletesAfterChecksumVerify(t *testing.T) {
	state := store.NewState(t.TempDir())
	tn, err := tenant.Create(state, "team-a", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bucket.Create(state, tn.ID, "docs")
	if err != nil {
		t.Fatal(err)
	}
	u, err := upload.Create(state, tn.ID, b.ID, "big.bin", 300)
	if err != nil {
		t.Fatal(err)
	}
	c1, err := chunk.Put(state, u.ID, 1, 150)
	if err != nil {
		t.Fatal(err)
	}
	// Second part has a zero size so the checksum verification must fail.
	if _, err := chunk.Put(state, u.ID, 2, 0); err != nil {
		t.Fatal(err)
	}
	if err := chunk.Seal(state, c1); err != nil {
		t.Fatal(err)
	}
	u.Status = store.UploadSealed
	if err := state.PutUpload(u); err != nil {
		t.Fatal(err)
	}
	if _, err := upload.Complete(state, u.ID); err == nil {
		t.Fatal("expected complete to fail when checksum verification fails")
	}
	after, _ := state.Upload(u.ID)
	if after.Status == store.UploadMerged {
		t.Fatal("upload marked merged although checksum verification failed")
	}
}
