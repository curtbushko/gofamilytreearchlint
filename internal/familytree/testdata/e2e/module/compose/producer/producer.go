package producer

type Store interface{ Read() }

type DB struct{}

func (DB) Save() {}

func Make() int { return 1 }
