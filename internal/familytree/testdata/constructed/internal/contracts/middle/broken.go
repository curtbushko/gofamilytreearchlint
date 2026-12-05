//go:build !corrected

package middle

type Store interface{ LocalRead() string }

//familytree:ignore FTA007 -- Separate UI terminology intentionally retained.
type Muted interface{ LocalMute() }

//familytree:ignore FTA999 -- Unknown but correctly formatted identifier.
func Unknown() {}

//familytree:ignore FTA7 -- A malformed identifier must not be repaired.
func Malformed() {}

//familytree:ignore FTA007 -- No matching warning exists here.
func Unused() {}
