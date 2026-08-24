package chunk

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"objectstore/internal/store"
)

var (
	ErrNotFound = errors.New("chunk not found")
	ErrNotSealed = errors.New("chunk is not sealed")
)

// Put stores one part of an upload session.
func Put(state *store.State, uploadID string, index int, size int64) (*store.Chunk, error) {
	c := &store.Chunk{
		ID:       uuid.NewString(),
		UploadID: uploadID,
		Index:    index,
		Size:     size,
		Status:   store.ChunkPending,
		StoredAt: time.Now().UTC(),
	}
	if err := state.PutChunk(c); err != nil {
		return nil, err
	}
	return c, nil
}

// Parts returns all parts of an upload session ordered by index.
func Parts(state *store.State, uploadID string) []*store.Chunk {
	return state.ChunksForUpload(uploadID)
}

// Seal marks one part as durably stored.
func Seal(state *store.State, c *store.Chunk) error {
	if c == nil {
		return ErrNotFound
	}
	if c.Status != store.ChunkPending {
		return nil
	}
	c.Status = store.ChunkSealed
	return state.PutChunk(c)
}

// IsSealed reports whether a part is durably stored.
func IsSealed(c *store.Chunk) bool {
	return c != nil && c.Status == store.ChunkSealed
}
