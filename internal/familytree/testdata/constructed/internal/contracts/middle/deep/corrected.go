//go:build corrected

package deep

type DB struct{}

func (DB) Fetch() string { return "record" }
