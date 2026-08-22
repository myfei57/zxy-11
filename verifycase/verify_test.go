package verifycase

import (
	"testing"

	"objectstore/internal/bucket"
	"objectstore/internal/object"
	"objectstore/internal/replicate"
	"objectstore/internal/store"
	"objectstore/internal/tenant"
)

func TestReplicationAckAfterTargetDurable(t *testing.T) {
	state := store.NewState(t.TempDir())
	tn, err := tenant.Create(state, "team-a", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	src, err := bucket.Create(state, tn.ID, "src")
	if err != nil {
		t.Fatal(err)
	}
	dst, err := bucket.Create(state, tn.ID, "dst")
	if err != nil {
		t.Fatal(err)
	}
	o, err := object.Register(state, src.ID, "a.txt", 100)
	if err != nil {
		t.Fatal(err)
	}
	task, err := replicate.Plan(state, o.ID, src.ID, dst.ID)
	if err != nil {
		t.Fatal(err)
	}
	// The target write never happened; acking must fail.
	if err := replicate.Ack(state, task.ID); err == nil {
		t.Fatal("expected ack to fail before the target object is durable")
	}
	after, _ := state.Replication(task.ID)
	if after.Status == store.ReplicationCompleted {
		t.Fatal("replication marked completed although the target was never written")
	}
}
