package down

import "example.test/fixtures/down/child/leaf"

//familytree:ignore FTA001 -- Hard rules must remain errors.
func Run() { leaf.Open() }
