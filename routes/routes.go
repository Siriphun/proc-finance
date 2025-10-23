package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/siriphun/proc-finance/app/finance"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	proc := finance.NewProcessor()
	handler := finance.NewHandler(proc)

	api := r.Group("/proc/finance")
	{
		api.POST("/calculate", handler.Calculate)
	}
	return r
}
