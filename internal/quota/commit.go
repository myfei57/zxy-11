package quota

import "objectstore/internal/store"

// Commit adds size bytes to the tenant ledger when an object is committed.
func Commit(state *store.State, tenantID string, size int64) error {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return ErrNotFound
	}
	t.UsedBytes += size
	return state.PutTenant(t)
}
