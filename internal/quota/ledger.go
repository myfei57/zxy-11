package quota

import "objectstore/internal/store"

// Reconcile recomputes the tenant ledger from actual object sizes so that
// deleted objects no longer inflate the used bytes.
func Reconcile(state *store.State, tenantID string) error {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return ErrNotFound
	}
	used := state.TenantUsedBytes(tenantID)
	if t.UsedBytes != used {
		t.UsedBytes = used
		return state.PutTenant(t)
	}
	return nil
}

// Ledger returns the recorded used bytes of a tenant.
func Ledger(state *store.State, tenantID string) (int64, error) {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return 0, ErrNotFound
	}
	return t.UsedBytes, nil
}

// Remaining returns how many bytes a tenant may still write.
func Remaining(state *store.State, tenantID string) (int64, error) {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return 0, ErrNotFound
	}
	used := state.TenantUsedBytes(tenantID)
	if t.LimitBytes <= 0 {
		return 0, nil
	}
	remaining := t.LimitBytes - used
	if remaining < 0 {
		return 0, nil
	}
	return remaining, nil
}
