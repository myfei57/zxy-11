package version

import (
	"errors"
	"time"

	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("version not found")
	ErrState    = errors.New("version is in an invalid state")
)

// Add records a new version for an object.
func Add(state *store.State, objectID string, number int) (*store.Version, error) {
	v := &store.Version{
		ObjectID:  objectID,
		Number:    number,
		Status:    store.ObjectActive,
		CreatedAt: time.Now().UTC(),
	}
	if err := state.PutVersion(v); err != nil {
		return nil, err
	}
	return v, nil
}

// Get returns a version of an object.
func Get(state *store.State, objectID string, number int) (*store.Version, error) {
	v, ok := state.Version(objectID, number)
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

// List returns all versions of an object.
func List(state *store.State, objectID string) []*store.Version {
	return state.VersionsForObject(objectID)
}
