package upload

import (
	"time"

	"objectstore/internal/chunk"
	"objectstore/internal/store"
)

// Seal marks the upload session sealed after every part is durably stored.
func Seal(state *store.State, id string) error {
	u, ok := state.Upload(id)
	if !ok {
		return ErrNotFound
	}
	if u.Status != store.UploadUploading && u.Status != store.UploadCreated {
		return ErrState
	}
	parts := chunk.Parts(state, id)
	if len(parts) == 0 {
		return ErrState
	}
	for _, c := range parts {
		if !chunk.IsSealed(c) {
			if err := chunk.Seal(state, c); err != nil {
				return err
			}
		}
	}
	u.Status = store.UploadSealed
	u.UpdatedAt = time.Now().UTC()
	return state.PutUpload(u)
}
