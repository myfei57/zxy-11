package object

import (
	"path/filepath"
	"time"

	"objectstore/internal/store"
)

// Delete marks an object as deleted (delete marker semantics).
func Delete(state *store.State, id string) error {
	o, ok := state.Object(id)
	if !ok {
		return ErrNotFound
	}
	o.Status = store.ObjectDeleted
	o.UpdatedAt = time.Now().UTC()
	return state.PutObject(o)
}

// Purge removes the object record entirely.
func Purge(state *store.State, id string) error {
	o, ok := state.Object(id)
	if !ok {
		return ErrNotFound
	}
	// Durably record the purge before removing the in-memory record so a
	// failed purge write never leaves an object half-removed.
	if err := store.SaveJSON(filepath.Join(state.Root(), "purges", id+".json"), o); err != nil {
		return err
	}
	return state.RemoveObject(id)
}
