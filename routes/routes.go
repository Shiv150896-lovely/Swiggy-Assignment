package routes

import (
	"swiggy-assignment/handler"
	"swiggy-assignment/middleware"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine, summaryHandler *handler.SummaryHandler) {
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.RequestID())

	router.POST("/submit", summaryHandler.Submit)
	router.GET("/status/:id", summaryHandler.Status)
	router.GET("/result/:id", summaryHandler.Result)
}
