package schedule

import (
	"objectstore/internal/quota"
	"objectstore/internal/store"
)

func reconcileTenant(state *store.State, tenantID string) error {
	return quota.Reconcile(state, tenantID)
}

func releaseQuota(state *store.State, tenantID string, size int64) error {
	return quota.ReleaseReserved(state, tenantID, size)
}
