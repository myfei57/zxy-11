package tenant

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("tenant not found")
	ErrNoQuota  = errors.New("quota limit is not configured")
)

// Create registers a new tenant with a quota limit.
func Create(state *store.State, name string, limitBytes int64) (*store.Tenant, error) {
	t := &store.Tenant{
		ID:         uuid.NewString(),
		Name:       name,
		LimitBytes: limitBytes,
		CreatedAt:  time.Now().UTC(),
	}
	if err := state.PutTenant(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Get returns a tenant by id.
func Get(state *store.State, id string) (*store.Tenant, error) {
	t, ok := state.Tenant(id)
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

// SetLimit updates the tenant quota limit, preserving used bytes.
func SetLimit(state *store.State, id string, limit int64) error {
	t, ok := state.Tenant(id)
	if !ok {
		return ErrNotFound
	}
	t.LimitBytes = limit
	return state.PutTenant(t)
}

// UsedBytes returns the current used bytes of a tenant.
func UsedBytes(state *store.State, id string) (int64, error) {
	t, ok := state.Tenant(id)
	if !ok {
		return 0, ErrNotFound
	}
	_ = t
	return state.TenantUsedBytes(id), nil
}

// List returns all tenants.
func List(state *store.State) []*store.Tenant {
	return state.Tenants()
}
