package Controller

import (
	"boilerplate-go/Config/DTO/ConfigStructs/Utilities"
	"boilerplate-go/Controller/Api/Articles"
	Api "boilerplate-go/Controller/Api/Examples"
	"boilerplate-go/Controller/Api/HealthCheckController"
)

type Controller struct {
	HealthCheck HealthCheckController.HealthCheckInterface
	Article     Articles.ArticleControllerInterface
	Example     Api.ControllerExample
}

func InitControllerApi(u ConfigStructs.Utilities) Controller {
	return Controller{
		HealthCheck: HealthCheckController.NewController(u),
		Article:     Articles.NewController(u),
		Example:     Api.NewControllerExample(u),
	}
}
