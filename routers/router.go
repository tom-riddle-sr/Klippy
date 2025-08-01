package routers

import (
	"klippy/handlers"

	"github.com/gin-gonic/gin"
)

func NewRouter(h *handlers.Handler) *gin.Engine {
	server := gin.Default()
	SetRouter(server, h)
	return server
}

func SetRouter(server *gin.Engine, handlers *handlers.Handler) {
	server.GET("/", func(c *gin.Context) { c.String(200, "Welcome to Klippy URL Shortener!") })
	server.POST("/api/shorten", handlers.GetShorten)
	server.GET("/:short_code", handlers.GetRedirectShortURL)
}
