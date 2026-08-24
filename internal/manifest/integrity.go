package manifest

import (
	"errors"

	"objectstore/internal/store"
)

var ErrIncomplete = errors.New("manifest references incomplete chunks")

// Verify checks that every referenced chunk exists and is sealed.
func Verify(state *store.State, objectID string) error {
	m, ok := state.Manifest(objectID)
	if !ok {
		return ErrIncomplete
	}
	for _, id := range m.ChunkIDs {
		c, ok := state.Chunk(id)
		if !ok || c.Status != store.ChunkSealed {
			return ErrIncomplete
		}
	}
	return nil
}
