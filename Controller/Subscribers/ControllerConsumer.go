package Subscribers

import (
	ConfigStructs "boilerplate-go/Config/DTO/ConfigStructs/Utilities"
	"boilerplate-go/Controller/Subscribers/ExampleSubscriberController"
)

type ControllerConsumer struct {
	ExampleConsumer ExampleSubscriberController.ExampleConsumerInterface
}

// constructure
func NewConsumerController(u ConfigStructs.Utilities) ControllerConsumer {
	return ControllerConsumer{
		ExampleConsumer: ExampleSubscriberController.NewConsumer(u),
	}
}
