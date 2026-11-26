package ConfigStructs

import (
	"boilerplate-go/Repositories"
	"boilerplate-go/Services/RabbitMQ"
)

type ModuleConfigs struct {
	Repo            Repositories.Repository
	RabbitPublish   RabbitMQ.ServiceInterface
	RabbitRepublish RabbitMQ.ServiceInterface
}
