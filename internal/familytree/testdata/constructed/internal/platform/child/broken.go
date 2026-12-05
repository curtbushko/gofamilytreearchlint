//go:build !corrected

package child

import (
	"example.test/dispatch/internal/platform"
	"example.test/dispatch/internal/platform/sibling"
)

func Run() string { return platform.Run() + sibling.Label() }
