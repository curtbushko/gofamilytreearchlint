//go:build corrected

package platform

import (
	"example.test/dispatch/internal/platform/child"
	"example.test/dispatch/internal/platform/sibling"
)

func Run() string { return sibling.Label() + ":" + child.Run() }
