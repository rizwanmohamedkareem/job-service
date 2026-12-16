package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

const RequestIdKey = "requestId"

func RequestIdGenerator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(context.WithValue(r.Context(), RequestIdKey, uuid.New()))
		next.ServeHTTP(w, r)
	})
}
