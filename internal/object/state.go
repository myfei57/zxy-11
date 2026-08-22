package object

import (
	"time"

	"objectstore/internal/store"
)

// MarkArchived flips an object to archived.
func MarkArchived(state *store.State, id string) error {
	o, ok := state.Object(id)
	if !ok {
		return ErrNotFound
	}
	o.Status = store.ObjectArchived
	o.UpdatedAt = time.Now().UTC()
	return state.PutObject(o)
}

// MarkActive flips an object back to active.
func MarkActive(state *store.State, id string) error {
	o, ok := state.Object(id)
	if !ok {
		return ErrNotFound
	}
	o.Status = store.ObjectActive
	o.UpdatedAt = time.Now().UTC()
	return state.PutObject(o)
}

// IsActive reports whether an object is readable.
func IsActive(o *store.Object) bool {
	return o != nil && o.Status == store.ObjectActive
}
