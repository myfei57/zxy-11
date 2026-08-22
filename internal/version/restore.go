package version

import (
	"time"

	"objectstore/internal/object"
	"objectstore/internal/store"
)

// Restore publishes a previous version as current after the delete marker
// tombstone is durably removed.
func Restore(state *store.State, objectID string, number int) error {
	v, ok := state.Version(objectID, number)
	if !ok {
		return ErrNotFound
	}
	o, ok := state.Object(objectID)
	if !ok {
		return object.ErrNotFound
	}
	if err := removeMarker(state, objectID); err != nil {
		return err
	}
	v.Status = store.ObjectActive
	v.CreatedAt = time.Now().UTC()
	if err := state.PutVersion(v); err != nil {
		return err
	}
	if err := object.MarkActive(state, objectID); err != nil {
		return err
	}
	o.Version = number
	o.Status = store.ObjectActive
	return state.PutObject(o)
}

// removeMarker durably removes the delete marker of an object version.
func removeMarker(state *store.State, objectID string) error {
	versions := state.VersionsForObject(objectID)
	for _, v := range versions {
		if v.Status == store.ObjectDeleted {
			v.Status = store.ObjectActive
			if err := state.PutVersion(v); err != nil {
				return err
			}
		}
	}
	return nil
}

// MarkDeleted sets a delete marker on the current version.
func MarkDeleted(state *store.State, objectID string, number int) error {
	v, ok := state.Version(objectID, number)
	if !ok {
		return ErrNotFound
	}
	v.Status = store.ObjectDeleted
	v.CreatedAt = time.Now().UTC()
	return state.PutVersion(v)
}
