package standard

import "io"

type Sink struct{}

func (Sink) Write(data []byte) (int, error) { return len(data), nil }

var _ io.Writer = Sink{}
