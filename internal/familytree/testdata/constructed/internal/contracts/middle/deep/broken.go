//go:build !corrected

package deep

import "example.test/dispatch/internal/contracts"

type DB struct{}

func (DB) Read() string { return "record" }

var Bound contracts.Store = DB{}
