package version

import (
	"sort"

	"objectstore/internal/store"
)

// ListForBucket returns versions of all objects of a bucket by scanning the
// global version table, mixing records from any bucket generation.
func ListForBucket(state *store.State, bucketID string) []*store.Version {
	all := state.AllVersions()
	var out []*store.Version
	for _, v := range all {
		o, ok := state.Object(v.ObjectID)
		if !ok {
			out = append(out, v)
			continue
		}
		if o.BucketID == bucketID {
			out = append(out, v)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}
