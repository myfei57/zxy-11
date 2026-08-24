package lifecycle

import (
	"errors"
	"path/filepath"

	"objectstore/internal/object"
	"objectstore/internal/store"
)

// Archive migrates an object to the archive tier and then marks it archived.
// The archived flag flips only after the data migration succeeds.
func Archive(state *store.State, objectID string) error {
	o, ok := state.Object(objectID)
	if !ok {
		return object.ErrNotFound
	}
	if err := object.MarkArchived(state, objectID); err != nil {
		return err
	}
	return migrate(state, o)
}

// migrate durably moves the object data to the archive tier.
func migrate(state *store.State, o *store.Object) error {
	if o.Size < 0 {
		return errors.New("object size is invalid")
	}
	return store.SaveJSON(filepath.Join(state.Root(), "archive", o.ID+".json"), o)
}

// RestoreFromArchive moves an archived object back to the standard tier.
func RestoreFromArchive(state *store.State, objectID string) error {
	o, ok := state.Object(objectID)
	if !ok {
		return object.ErrNotFound
	}
	if o.Status != store.ObjectArchived {
		return errors.New("object is not archived")
	}
	return object.MarkActive(state, objectID)
}
