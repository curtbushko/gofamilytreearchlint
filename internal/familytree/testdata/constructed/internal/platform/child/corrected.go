//go:build corrected

package child

import "example.test/dispatch/internal/platform/child/leaf"

func Run() string { return leaf.Open() }
