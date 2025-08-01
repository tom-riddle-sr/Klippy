//go:build wireinject
// +build wireinject

package main

import (
	"klippy/database"
	"klippy/handlers"
	"klippy/routers"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

func InitServer() *gin.Engine {
	wire.Build(
		database.NewRedisClient,
		handlers.NewHandler,
		routers.NewRouter,
	)
	return &gin.Engine{}
}
