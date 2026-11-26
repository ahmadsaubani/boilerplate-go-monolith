package Routes

import (
	"boilerplate-go/Controller"
	"boilerplate-go/Libraries/Helpers"
	"boilerplate-go/Routes/groups"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Routes struct {
	Controller Controller.Controller
	Gin        *gin.Engine
}

func (app *Routes) CollectRoutes() *gin.Engine {

	appRoute := app.Gin
	apiGroup := groups.RoutesGroupCollection
	appRoute.NoRoute(func(c *gin.Context) {
		Helpers.HttpResponseError(
			c,
			"route not found",
			http.StatusNotFound,
		)
	})

	appRoute.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "running",
		})
	})
	
	appRoute.GET("/ping", app.Controller.HealthCheck.Ping)

	articleGroup := appRoute.Group("/api/v1")
	apiGroup.ArticleGroup.ArticleApiGroup(articleGroup, app.Controller.Article)

	example := appRoute.Group("/example")
	apiGroup.Example.ExampleApiGroup(example, app.Controller.Example)
	return appRoute
}
