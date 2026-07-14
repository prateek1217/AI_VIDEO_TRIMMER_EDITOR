// Package idgen generates random session/job IDs without pulling in an
// external UUID dependency.
package idgen

import (
	"crypto/rand"
	"encoding/hex"
)

func New() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		panic(err) // crypto/rand failing means the platform RNG is broken
	}
	return hex.EncodeToString(buf)
}
