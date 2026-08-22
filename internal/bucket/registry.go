package bucket

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
)

var (
	ErrNotFound    = errors.New("bucket not found")
	ErrNotActive   = errors.New("bucket is not active")
	ErrNotDeleting = errors.New("bucket is not in deleting state")
)

// Create registers a new bucket under a tenant.
func Create(state *store.State, tenantID, name string) (*store.Bucket, error) {
	if _, ok := state.Tenant(tenantID); !ok {
		return nil, tenantErr(tenantID)
	}
	b := &store.Bucket{
		ID:         uuid.NewString(),
		TenantID:   tenantID,
		Name:       name,
		Status:     store.BucketActive,
		Generation: 1,
		CreatedAt:  time.Now().UTC(),
	}
	if err := state.PutBucket(b); err != nil {
		return nil, err
	}
	return b, nil
}

// Get returns a bucket by id.
func Get(state *store.State, id string) (*store.Bucket, error) {
	b, ok := state.Bucket(id)
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

// Recreate deletes the current generation and starts a fresh generation.
func Recreate(state *store.State, id string) (*store.Bucket, error) {
	b, ok := state.Bucket(id)
	if !ok {
		return nil, ErrNotFound
	}
	b.Generation++
	b.Status = store.BucketActive
	b.DeletedAt = time.Time{}
	if err := state.PutBucket(b); err != nil {
		return nil, err
	}
	return b, nil
}

// List returns all buckets.
func List(state *store.State) []*store.Bucket {
	return state.Buckets()
}

func tenantErr(_ string) error {
	return errors.New("tenant not found")
}
