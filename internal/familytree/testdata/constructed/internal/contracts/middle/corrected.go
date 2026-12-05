//go:build corrected

package middle

import "example.test/dispatch/internal/contracts/middle/deep"

type Driver interface{ Fetch() string }

type Bridge struct{ driver Driver }

func New() Bridge             { return Bridge{driver: deep.DB{}} }
func (b Bridge) Read() string { return b.driver.Fetch() }

//familytree:ignore FTA007 -- Separate UI terminology intentionally retained.
type Muted interface{ LocalMute() }
