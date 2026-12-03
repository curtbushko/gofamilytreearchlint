package consumer

type Store interface{ Save() }

func Use(makeValue func() int) int { return makeValue() }

func Save(store Store) { store.Save() }
