package object

import (
	"objectstore/internal/manifest"
	"objectstore/internal/store"
)

// Read resolves the manifest and chunk list of an object for download.
func Read(state *store.State, id string) (*store.Manifest, []string, error) {
	o, ok := state.Object(id)
	if !ok {
		return nil, nil, ErrNotFound
	}
	if !IsActive(o) {
		return nil, nil, ErrTerminal
	}
	m, ok := manifest.Get(state, id)
	if !ok {
		return nil, nil, manifest.ErrIncomplete
	}
	return m, m.ChunkIDs, nil
}

// SizeOf returns the readable size of an object.
func SizeOf(state *store.State, id string) (int64, error) {
	o, ok := state.Object(id)
	if !ok {
		return 0, ErrNotFound
	}
	if !IsActive(o) {
		return 0, ErrTerminal
	}
	return manifest.Size(state, id), nil
}
