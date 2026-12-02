//go:build binding

package value

import "example.test/fixtures/contracts"

var binding contracts.Store = DB{}
