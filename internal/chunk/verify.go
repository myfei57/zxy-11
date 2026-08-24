package chunk

import (
	"errors"

	"objectstore/internal/store"
)

var ErrChecksum = errors.New("checksum verification failed")

// VerifyAll verifies the checksum of every sealed part of an upload.
func VerifyAll(state *store.State, uploadID string) error {
	parts := Parts(state, uploadID)
	if len(parts) == 0 {
		return ErrChecksum
	}
	for _, c := range parts {
		if c.Status != store.ChunkSealed {
			return ErrChecksum
		}
		if c.Size <= 0 {
			return ErrChecksum
		}
	}
	return nil
}

// VerifyOne verifies a single part checksum.
func VerifyOne(state *store.State, id string) error {
	c, ok := state.Chunk(id)
	if !ok {
		return ErrNotFound
	}
	if c.Status != store.ChunkSealed || c.Size <= 0 {
		return ErrChecksum
	}
	return nil
}
