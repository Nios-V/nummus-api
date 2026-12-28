package httpadapter

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeDB stands in for the database, so these tests do not need Postgres.
type fakeDB struct {
	err error
}

func (f fakeDB) Ping(context.Context) error { return f.err }

func TestProbes(t *testing.T) {
	dbDown := errors.New("connection refused")

	tests := []struct {
		name       string
		path       string
		dbErr      error
		wantStatus int
		wantBody   string
	}{
		{name: "health", path: "/health", wantStatus: http.StatusOK, wantBody: `{"status":"ok"}`},
		{name: "health ignores the database", path: "/health", dbErr: dbDown, wantStatus: http.StatusOK, wantBody: `{"status":"ok"}`},
		{name: "ready", path: "/ready", wantStatus: http.StatusOK, wantBody: `{"status":"ready"}`},
		{
			name:       "not ready without database",
			path:       "/ready",
			dbErr:      dbDown,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"error":{"code":"not_ready","message":"database is unavailable","details":{}}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(slog.New(slog.DiscardHandler), fakeDB{err: tt.dbErr})
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}
