package compose

import (
	"example.test/fixtures/compose/consumer"
	"example.test/fixtures/compose/producer"
)

func Run() { consumer.Use(producer.Make) }
