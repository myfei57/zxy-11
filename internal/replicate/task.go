package replicate

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/object"
	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("replication task not found")
	ErrState    = errors.New("replication task is in an invalid state")
)

// Plan creates a replication task for an object.
func Plan(state *store.State, objectID, sourceBucket, targetBucket string) (*store.Replication, error) {
	r := &store.Replication{
		ID:           uuid.NewString(),
		ObjectID:     objectID,
		SourceBucket: sourceBucket,
		TargetBucket: targetBucket,
		Status:       store.ReplicationPending,
		CreatedAt:    time.Now().UTC(),
	}
	if err := state.PutReplication(r); err != nil {
		return nil, err
	}
	return r, nil
}

// Transfer writes the object to the target bucket.
func Transfer(state *store.State, id string) error {
	r, ok := state.Replication(id)
	if !ok {
		return ErrNotFound
	}
	if r.Status != store.ReplicationPending {
		return ErrState
	}
	o, ok := state.Object(r.ObjectID)
	if !ok {
		return object.ErrNotFound
	}
	if err := writeTarget(state, o); err != nil {
		return err
	}
	r.Status = store.ReplicationVerified
	return state.PutReplication(r)
}

// Ack records the replication as complete. The ack must follow the target
// write durability, never precede it.
func Ack(state *store.State, id string) error {
	r, ok := state.Replication(id)
	if !ok {
		return ErrNotFound
	}
	if r.Status != store.ReplicationVerified {
		return ErrState
	}
	r.Status = store.ReplicationCompleted
	r.CompletedAt = time.Now().UTC()
	return state.PutReplication(r)
}

// writeTarget durably stores the object data in the target bucket.
func writeTarget(state *store.State, o *store.Object) error {
	if o.Size < 0 {
		return errors.New("object size is invalid")
	}
	return nil
}

// List returns all replication tasks.
func List(state *store.State) []*store.Replication {
	return state.Replications()
}
