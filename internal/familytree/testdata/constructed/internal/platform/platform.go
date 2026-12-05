//go:build !corrected

package platform

import "example.test/dispatch/internal/platform/child/leaf"

//familytree:ignore FTA001 -- This deliberately cannot exempt a hard rule.
func Run() string { return leaf.Open() }
