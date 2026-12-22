// Package store keeps scores. For now it has one kind of store: File, which
// keeps them in a JSON file.
package store

import "errors"

// ErrLimit is returned by Top when limit is not a positive number.
var ErrLimit = errors.New("limit must be at least 1")
