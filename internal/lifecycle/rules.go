package lifecycle

import (
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
)

// AddRule registers a lifecycle rule for a bucket.
func AddRule(state *store.State, bucketID, prefix string, archiveDays, expireDays int) (*store.LifecycleRule, error) {
	r := &store.LifecycleRule{
		ID:          uuid.NewString(),
		BucketID:    bucketID,
		Prefix:      prefix,
		ArchiveDays: archiveDays,
		ExpireDays:  expireDays,
	}
	if err := state.PutRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

// Evaluate finds rules matching a bucket and returns them.
func Evaluate(state *store.State, bucketID string) []*store.LifecycleRule {
	return state.RulesForBucket(bucketID)
}

// Due returns whether an object created at t is due for archiving under the rule.
func Due(t time.Time, days int) bool {
	return days > 0 && time.Since(t) >= time.Duration(days)*24*time.Hour
}
