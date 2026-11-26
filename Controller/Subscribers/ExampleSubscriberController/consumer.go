package ExampleSubscriberController

import (
	ConfigStructs "boilerplate-go/Config/DTO/ConfigStructs/Utilities"
	DTO "boilerplate-go/DTO/Example"
	"boilerplate-go/Libraries/Helpers"

	"encoding/json"
	"fmt"
	"net/http"

	"github.com/streadway/amqp"
)

type ExampleConsumerInterface interface {
	ExampleSubscriberController(data amqp.Delivery, rabbitChannel *amqp.Channel)
	ExampleSubscriberRPCController(data amqp.Delivery, rabbitChannel *amqp.Channel)
	ExampleSubscriberNonRPCController(data amqp.Delivery, rabbitChannel *amqp.Channel)
}

func NewConsumer(o ConfigStructs.Utilities) ExampleConsumerInterface {
	return &exampleConsumer{o}
}

func (o exampleConsumer) ExampleSubscriberController(data amqp.Delivery, rabbitChannel *amqp.Channel) {

	var params ConfigStructs.Utilities
	err := json.Unmarshal(data.Body, &params)
	if err != nil {
		dataResponse := Helpers.SetResponsePublisher(err.Error(), nil, 400)
		err = o.Rabbit.ReplyRpc(data, rabbitChannel, dataResponse)
		if err != nil {
			return
		}
		return
	}

	msg, err := o.RabbitRepublish.PublishRpc("bindingKey",
		"exchangeName", "data")
	if err != nil {
		return
	}

	respRPC := Helpers.GetResponseFromRPCReply(msg)
	if respRPC.Code != http.StatusOK {
		return
	}

	dataResponse := Helpers.SetResponsePublisher("", http.StatusText(http.StatusOK), http.StatusOK)
	err = o.Rabbit.ReplyRpc(data, rabbitChannel, dataResponse)
	if err != nil {
		return
	}
	return
}

func (o exampleConsumer) ExampleSubscriberRPCController(data amqp.Delivery, rabbitChannel *amqp.Channel) {
	var params DTO.ExampleRPC
	err := json.Unmarshal(data.Body, &params)
	if err != nil {
		dataResponse := Helpers.SetResponsePublisher(err.Error(), nil, 400)
		err = o.Rabbit.ReplyRpc(data, rabbitChannel, dataResponse)
		if err != nil {
			return
		}
		return
	}

	resp := make(map[string]interface{})
	resp["your_name"] = params.YourName

	dataResponse := Helpers.SetResponsePublisher("", resp, http.StatusOK)
	err = o.Rabbit.ReplyRpc(data, rabbitChannel, dataResponse)
	if err != nil {
		return
	}
	return
}

func (o exampleConsumer) ExampleSubscriberNonRPCController(data amqp.Delivery, rabbitChannel *amqp.Channel) {
	var params DTO.ExampleRPC
	err := json.Unmarshal(data.Body, &params)
	if err != nil {
		return
	}
	exampleModule := o.Modules.ExampleModule
	exists := exampleModule.IsExists(params.YourName)

	if !exists {
		fmt.Println("No data provided ")
		return
	}
	fmt.Println("data provided : ", params.YourName)
	return
}
