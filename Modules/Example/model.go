package Example

import (
	ConfigStructs "boilerplate-go/Config/DTO/ConfigStructs/ModuleConfigs"
	"boilerplate-go/Repositories"
	"boilerplate-go/Services/RabbitMQ"
)

type example struct {
	repo            Repositories.Repository
	rabbit          RabbitMQ.ServiceInterface
	rabbitRepublish RabbitMQ.ServiceInterface
}

type ExampleModules interface {
	IsExists(yourName string) (res bool)
}

func NewExampleModules(moduleConfig ConfigStructs.ModuleConfigs) ExampleModules {
	return &example{
		repo:            moduleConfig.Repo,
		rabbit:          moduleConfig.RabbitPublish,
		rabbitRepublish: moduleConfig.RabbitRepublish,
	}
}
