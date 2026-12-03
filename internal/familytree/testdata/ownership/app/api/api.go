package api

import "example.com/ownership/pkg/wire"

type Alias = wire.Message

func Value() Alias { return Alias{} }
