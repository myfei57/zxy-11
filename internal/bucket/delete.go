package bucket

import (
	"objectstore/internal/object"
	"objectstore/internal/store"
)

// Delete purges every contained object before the bucket is marked deleted.
// The bucket stays active until all object purges succeed, so a failed purge
// never strands the bucket half-deleted with orphaned objects still on disk.
// Because the bucket remains active on failure, the request can be retried;
// objects already purged are skipped.
func Delete(state *store.State, id string) error {
	b, ok := state.Bucket(id)
	if !ok {
		return ErrNotFound
	}
	if b.Status != store.BucketActive {
		return ErrNotActive
	}
	for _, o := range state.BucketObjects(id) {
		if err := object.Purge(state, o.ID); err != nil && err != object.ErrNotFound {
			return err
		}
	}
	b.Status = store.BucketPurged
	return state.PutBucket(b)
}
