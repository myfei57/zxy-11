package version

import (
	"sort"

	"objectstore/internal/store"
)

// ListForBucket returns versions of all objects in a bucket, newest first.
func ListForBucket(state *store.State, bucketID string) []*store.Version {
	b, ok := state.Bucket(bucketID)
	if !ok {
		return nil
	}
	objects := state.BucketObjects(bucketID)
	var out []*store.Version
	for _, o := range objects {
		if o.Generation != b.Generation {
			continue
		}
		out = append(out, state.VersionsForObject(o.ID)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}
