package upload

import (
	"time"

	"objectstore/internal/chunk"
	"objectstore/internal/manifest"
	"objectstore/internal/object"
	"objectstore/internal/quota"
	"objectstore/internal/store"
)

// Complete assembles the sealed parts, verifies the checksum and commits the object.
func Complete(state *store.State, id string) (*store.Object, error) {
	u, ok := state.Upload(id)
	if !ok {
		return nil, ErrNotFound
	}
	if u.Status != store.UploadSealed {
		return nil, ErrState
	}
	// Verify the integrity of every part before committing anything durable.
	// Computing the checksum first guarantees a corrupt part can never reach the
	// store: if this fails we return early, before any object record, manifest or
	// merged status is written, so there is nothing for a later read to pick up.
	if err := chunk.VerifyAll(state, id); err != nil {
		return nil, err
	}
	o, err := object.Register(state, u.BucketID, u.Key, u.Reserved)
	if err != nil {
		return nil, err
	}
	parts := chunk.Parts(state, id)
	m := manifest.Build(state, o.ID, id, parts)
	if err := state.PutManifest(m); err != nil {
		return nil, err
	}
	u.Status = store.UploadMerged
	u.UpdatedAt = time.Now().UTC()
	if err := state.PutUpload(u); err != nil {
		return nil, err
	}
	return o, nil
}

// Abort closes an upload session and releases its reserved quota bytes.
func Abort(state *store.State, id string) error {
	u, ok := state.Upload(id)
	if !ok {
		return ErrNotFound
	}
	if u.Status == store.UploadMerged || u.Status == store.UploadAborted {
		return ErrState
	}
	if err := quota.ReleaseReserved(state, u.TenantID, u.Reserved); err != nil {
		return err
	}
	u.Status = store.UploadAborted
	u.UpdatedAt = time.Now().UTC()
	return state.PutUpload(u)
}
