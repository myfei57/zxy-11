package quota

import (
	"errors"

	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("tenant not found")
	ErrExceeded = errors.New("tenant quota exceeded")
)

// Check verifies that adding size bytes stays within the tenant quota.
func Check(state *store.State, tenantID string, size int64) error {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return ErrNotFound
	}
	used := state.TenantUsedBytes(tenantID)
	if t.LimitBytes > 0 && used+size > t.LimitBytes {
		return ErrExceeded
	}
	return nil
}

// Used returns the recomputed used bytes of a tenant.
func Used(state *store.State, tenantID string) int64 {
	return state.TenantUsedBytes(tenantID)
}
