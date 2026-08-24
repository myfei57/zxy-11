package upload

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
	"objectstore/internal/quota"
)

var (
	ErrNotFound  = errors.New("upload session not found")
	ErrState     = errors.New("upload session is not in the required state")
	ErrNoQuota   = errors.New("tenant quota is exhausted")
)

// Create starts a new upload session and reserves quota bytes.
func Create(state *store.State, tenantID, bucketID, key string, size int64) (*store.UploadSession, error) {
	t, ok := state.Tenant(tenantID)
	if !ok {
		return nil, ErrNoQuota
	}
	used := state.TenantUsedBytes(tenantID)
	if t.LimitBytes > 0 && used+size > t.LimitBytes {
		return nil, ErrNoQuota
	}
	u := &store.UploadSession{
		ID:        uuid.NewString(),
		BucketID:  bucketID,
		Key:       key,
		Status:    store.UploadCreated,
		TenantID:  tenantID,
		Reserved:  size,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := state.PutUpload(u); err != nil {
		return nil, err
	}
	if err := quota.Reserve(state, tenantID, size); err != nil {
		return nil, err
	}
	return u, nil
}

// Get returns an upload session by id.
func Get(state *store.State, id string) (*store.UploadSession, error) {
	u, ok := state.Upload(id)
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

// List returns all sessions.
func List(state *store.State) []*store.UploadSession {
	return state.Uploads()
}

// Active returns non-terminal sessions.
func Active(state *store.State) []*store.UploadSession {
	return state.ActiveUploads()
}
