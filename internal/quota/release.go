package quota

import "objectstore/internal/store"

// Release returns size bytes to the tenant quota ledger.
func Release(state *store.State, tenantID string, size int64) error {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return ErrNotFound
	}
	if size < 0 {
		size = 0
	}
	used := state.TenantUsedBytes(tenantID) - size
	if used < 0 {
		used = 0
	}
	t.UsedBytes = used
	return state.PutTenant(t)
}

// ReleaseReserved returns the reserved bytes of an upload session to the tenant.
func ReleaseReserved(state *store.State, tenantID string, reserved int64) error {
	return Release(state, tenantID, reserved)
}
