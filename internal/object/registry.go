package object

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("object not found")
	ErrTerminal = errors.New("object is in a terminal state")
)

// Register creates a new object record in active state.
func Register(state *store.State, bucketID, key string, size int64) (*store.Object, error) {
	generation := 1
	if b, ok := state.Bucket(bucketID); ok {
		generation = b.Generation
	}
	o := &store.Object{
		ID:        uuid.NewString(),
		BucketID:  bucketID,
		Key:       key,
		Generation: generation,
		Status:    store.ObjectActive,
		Version:   1,
		Size:      size,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := state.PutObject(o); err != nil {
		return nil, err
	}
	return o, nil
}

// Get returns an object by id.
func Get(state *store.State, id string) (*store.Object, error) {
	o, ok := state.Object(id)
	if !ok {
		return nil, ErrNotFound
	}
	return o, nil
}

// ListInBucket returns active objects of a bucket.
func ListInBucket(state *store.State, bucketID string) []*store.Object {
	return state.ObjectsInBucket(bucketID)
}
