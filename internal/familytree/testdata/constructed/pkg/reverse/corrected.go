//go:build corrected

package reverse

// Global helpers receive data; they do not reach into governed implementations.
func Status(value string) string { return value }
