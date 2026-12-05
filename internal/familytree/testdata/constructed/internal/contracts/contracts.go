package contracts

type Store interface{ Read() string }
type Muted interface{ Mute() }

func Version() string { return "v1" }
