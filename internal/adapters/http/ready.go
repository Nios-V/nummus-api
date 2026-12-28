package httpadapter

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const readyTimeout = 2 * time.Second

// Pinger is anything that can check its connection, such as the database pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

type readyResponse struct {
	Status string `json:"status"`
}

// ready reports whether the service can handle traffic. The cause of a failure
// goes to the log, not to the response, because the route is public.
func ready(logger *slog.Logger, db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			logger.ErrorContext(ctx, "database not ready", "error", err)
			respondError(c, http.StatusServiceUnavailable, "not_ready", "database is unavailable")
			return
		}
		c.JSON(http.StatusOK, readyResponse{Status: "ready"})
	}
}
