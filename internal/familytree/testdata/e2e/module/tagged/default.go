//go:build !alternate

package tagged

import "example.test/fixtures/tagged/child"

func Run() { child.Open() }
