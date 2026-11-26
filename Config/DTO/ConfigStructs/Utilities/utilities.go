package ConfigStructs

import (
	"boilerplate-go/Modules"
	"boilerplate-go/Services/Emails"
	"boilerplate-go/Services/RabbitMQ"
)

type Utilities struct {
	Rabbit          RabbitMQ.ServiceInterface
	RabbitRepublish RabbitMQ.ServiceInterface
	Email           Emails.EmailServices
	Modules         Modules.Modules
}
