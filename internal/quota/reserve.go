package quota

import "objectstore/internal/store"

// Reserve adds size bytes to the tenant ledger as a provisional reservation.
func Reserve(state *store.State, tenantID string, size int64) error {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return ErrNotFound
	}
	t.UsedBytes += size
	return state.PutTenant(t)
}
