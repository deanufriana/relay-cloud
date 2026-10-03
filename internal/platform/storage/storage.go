// Package storage abstracts where uploaded files live (PRD §5.4).
//
// Contract: the database only ever stores a RELATIVE KEY such as
// "products/BRG-001.jpg". A fetchable URL is derived at read time via URLFor, which
// is what makes switching STORAGE_DRIVER from local to s3 a zero-migration change.
package storage

import (
	"context"
	"io"
)

// Storage is the whole interface. Two implementations ship: LocalDisk (default) and
// S3.
type Storage interface {
	// Put writes r at key, replacing any existing object.
	Put(ctx context.Context, key string, r io.Reader) error
	// Get opens the object for reading.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete removes the object. Deleting a missing key is not an error.
	Delete(ctx context.Context, key string) error
	// URLFor resolves a key to something an <img src> can load.
	URLFor(key string) string
}
