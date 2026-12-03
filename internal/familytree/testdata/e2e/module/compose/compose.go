package compose

import (
	"example.test/fixtures/compose/consumer"
	"example.test/fixtures/compose/producer"
)

func Run() {
	consumer.Use(producer.Make)
	value := producer.DB{}
	consumer.Save(value)
	consumer.Use(func() int {
		value.Save()
		return producer.Make()
	})
}
