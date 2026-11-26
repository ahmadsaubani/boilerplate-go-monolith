package Api

import (
	ConfigStructs "boilerplate-go/Config/DTO/ConfigStructs/Utilities"
	"boilerplate-go/Constant"
	DTO "boilerplate-go/DTO/Example"
	"boilerplate-go/Libraries/Helpers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewControllerExample(u ConfigStructs.Utilities) ControllerExample {
	return &exampleApi{u}
}

type ControllerExample interface {
	ExamplePingController(g *gin.Context)
	ExamplePublishToRabbit(g *gin.Context)
	ExamplePublishToRabbitNonRPC(g *gin.Context)
}

func (c exampleApi) ExamplePingController(g *gin.Context) {

	data := map[string]interface{}{
		"message": "pong",
	}
	Helpers.HttpResponseSuccess(g, data)
	return

}

func (c exampleApi) ExamplePublishToRabbit(g *gin.Context) {
	var dataRequest DTO.ExampleRPC
	err := g.ShouldBind(&dataRequest)
	if err != nil {
		Helpers.HttpResponseError(g, err.Error(), http.StatusInternalServerError)
		return
	}
	if dataRequest.YourName == "" {
		Helpers.HttpResponseError(g, "Your name is required", http.StatusBadRequest)
		return
	}

	msgData, err := c.Rabbit.PublishRpc(Constant.ExampleRabbitKey, Constant.ExampleExchange, dataRequest)
	if err != nil {
		return
	}
	respRPC := Helpers.GetResponseFromRPCReply(msgData)
	if respRPC.Code != http.StatusOK {
		if respRPC.Code == http.StatusInternalServerError {
			Helpers.HttpResponseError(g, respRPC.Data, http.StatusBadRequest)
		}
		return
	}

	Helpers.HttpResponseSuccess(g, respRPC.Data)
	return
}

func (c exampleApi) ExamplePublishToRabbitNonRPC(g *gin.Context) {
	var dataRequest DTO.ExampleRPC
	err := g.ShouldBind(&dataRequest)
	if err != nil {
		Helpers.HttpResponseError(g, err.Error(), http.StatusInternalServerError)
		return
	}

	err = c.Rabbit.Publish(Constant.ExampleNonRPCRabbitKey, Constant.ExampleExchange, dataRequest)
	if err != nil {
		return
	}

	data := map[string]interface{}{
		"data": "non rpc berhasil dikirim",
	}

	Helpers.HttpResponseSuccess(g, data)
	return
}
