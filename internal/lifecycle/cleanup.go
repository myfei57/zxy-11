package lifecycle

import (
	"errors"

	"objectstore/internal/object"
	"objectstore/internal/store"
	"objectstore/internal/version"
)

var ErrNotDeleted = errors.New("object is not deleted")

// Cleanup expires an object: it removes the delete marker first, then expires
// the underlying data, so a failed marker removal never leaves data already gone.
func Cleanup(state *store.State, objectID string, currentVersion int) error {
	o, ok := state.Object(objectID)
	if !ok {
		return object.ErrNotFound
	}
	if o.Status != store.ObjectDeleted {
		return ErrNotDeleted
	}
	if err := removeMarker(state, objectID, currentVersion); err != nil {
		return err
	}
	return object.Purge(state, objectID)
}

// removeMarker durably removes the delete marker before data expiration.
func removeMarker(state *store.State, objectID string, number int) error {
	v, ok := state.Version(objectID, number)
	if !ok {
		return version.ErrNotFound
	}
	if v.Status != store.ObjectDeleted {
		return version.ErrState
	}
	v.Status = store.ObjectActive
	return state.PutVersion(v)
}
