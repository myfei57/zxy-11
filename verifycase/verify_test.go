package verifycase

import (
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/object"
	"objectstore/internal/quota"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
)

func TestQuotaLedgerReconcilesAfterDelete(t *testing.T) {
	state := store.NewState(t.TempDir())
	tn, err := tenant.Create(state, "team-a", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bucket.Create(state, tn.ID, "docs")
	if err != nil {
		t.Fatal(err)
	}
	o1, err := object.Register(state, b.ID, "a.txt", 400)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := object.Register(state, b.ID, "b.txt", 200)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate committed usage by reserving it in the ledger.
	if err := quota.Reserve(state, tn.ID, 600); err != nil {
		t.Fatal(err)
	}
	if err := object.Delete(state, o1.ID); err != nil {
		t.Fatal(err)
	}
	if err := object.Delete(state, o2.ID); err != nil {
		t.Fatal(err)
	}
	if err := quota.Reconcile(state, tn.ID); err != nil {
		t.Fatal(err)
	}
	ledger, err := quota.Ledger(state, tn.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ledger != 0 {
		t.Fatalf("tenant ledger %d after deleting all objects, want 0", ledger)
	}
}
