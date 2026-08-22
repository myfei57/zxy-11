package bucket

import (
	"objectstore/internal/object"
	"objectstore/internal/store"
)

// Delete purges all contained objects first, then marks the bucket deleted.
// The bucket state flips only after every object purge is durably recorded.
func Delete(state *store.State, id string) error {
	b, ok := state.Bucket(id)
	if !ok {
		return ErrNotFound
	}
	if b.Status != store.BucketActive {
		return ErrNotActive
	}
	b.Status = store.BucketDeleting
	for _, o := range state.BucketObjects(id) {
		if err := object.Purge(state, o.ID); err != nil {
			return err
		}
	}
	b.Status = store.BucketPurged
	return state.PutBucket(b)
}
