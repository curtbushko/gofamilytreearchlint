//go:build !corrected

package reverse

import "example.test/dispatch/internal/contracts"

func Status() string { return contracts.Version() }
