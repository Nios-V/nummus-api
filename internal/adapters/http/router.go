// Package httpadapter translates HTTP requests into application use cases.
// It is not named "http" to avoid clashing with the standard library package.
package httpadapter

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter registers the routes. It returns the standard http.Handler, so
// callers do not depend on Gin.
func NewRouter(logger *slog.Logger, db Pinger) http.Handler {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", health)
	router.GET("/ready", ready(logger, db))

	return router
}
