package main

import (
	"example.test/dispatch/internal/contracts"
	"example.test/dispatch/internal/platform"
	"fmt"
)

func main() { fmt.Println(contracts.Read(), platform.Run()) }
