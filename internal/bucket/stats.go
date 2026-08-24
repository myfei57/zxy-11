package bucket

import (
	"objectstore/internal/object"
	"objectstore/internal/store"
)

// Stats summarizes one bucket's object counts and bytes.
type Stats struct {
	BucketID  string `json:"bucket_id"`
	Objects   int    `json:"objects"`
	Active    int    `json:"active"`
	Archived  int    `json:"archived"`
	Deleted   int    `json:"deleted"`
	TotalSize int64  `json:"total_size"`
}

// StatsOf computes the object statistics of a bucket.
func StatsOf(state *store.State, bucketID string) Stats {
	all := state.BucketObjects(bucketID)
	s := Stats{BucketID: bucketID}
	for _, o := range all {
		s.Objects++
		s.TotalSize += o.Size
		switch o.Status {
		case store.ObjectActive:
			s.Active++
		case store.ObjectArchived:
			s.Archived++
		case store.ObjectDeleted:
			s.Deleted++
		}
	}
	return s
}

// ListStats returns statistics for every active bucket.
func ListStats(state *store.State) []Stats {
	var out []Stats
	for _, b := range state.Buckets() {
		if b.Status == store.BucketPurged {
			continue
		}
		out = append(out, StatsOf(state, b.ID))
	}
	return out
}

// ObjectsOf returns the object summaries of a bucket.
func ObjectsOf(state *store.State, bucketID string) []*store.Object {
	return object.ListInBucket(state, bucketID)
}
