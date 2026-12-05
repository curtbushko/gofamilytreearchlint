//go:build corrected

package contracts

import "example.test/dispatch/internal/contracts/middle"

func Read() string {
	var store Store = middle.New()
	return store.Read()
}
