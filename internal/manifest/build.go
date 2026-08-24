package manifest

import (
	"objectstore/internal/store"
)

// Build assembles the object manifest from the sealed parts.
func Build(state *store.State, objectID, uploadID string, parts []*store.Chunk) *store.Manifest {
	ids := make([]string, 0, len(parts))
	var size int64
	for _, c := range parts {
		ids = append(ids, c.ID)
		size += c.Size
	}
	return &store.Manifest{
		ObjectID: objectID,
		UploadID: uploadID,
		ChunkIDs: ids,
		Size:     size,
	}
}

// Get returns the manifest of an object.
func Get(state *store.State, objectID string) (*store.Manifest, bool) {
	return state.Manifest(objectID)
}

// Size returns the assembled size of an object from its manifest.
func Size(state *store.State, objectID string) int64 {
	m, ok := state.Manifest(objectID)
	if !ok {
		return 0
	}
	return m.Size
}
