package httpadapter

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter() http.Handler {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", health)

	return router
}
