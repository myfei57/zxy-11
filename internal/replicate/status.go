package replicate

import "objectstore/internal/store"

// IsComplete reports whether a replication task finished.
func IsComplete(r *store.Replication) bool {
	return r != nil && r.Status == store.ReplicationCompleted
}

// PendingTasks returns replication tasks still waiting for transfer.
func PendingTasks(state *store.State) []*store.Replication {
	var out []*store.Replication
	for _, r := range state.Replications() {
		if r.Status == store.ReplicationPending {
			out = append(out, r)
		}
	}
	return out
}
