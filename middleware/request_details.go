package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const (
	requestIdKey        = "request_id"
	requestTimestampKey = "timestamp"
)

type RequestDetails struct {
	RequestId string
	Timestamp time.Time
}

func newRequestId() string {
	return uuid.New().String()
}

// Get the request details from the context or panic as it's a core functionaliy
func GetRequestDetails(ctx context.Context) RequestDetails {
	logger.Debug("extracting context")
	return RequestDetails{
		RequestId: ctx.Value(requestIdKey).(string),
		Timestamp: ctx.Value(requestTimestampKey).(time.Time),
	}
}

func addRequestDetailsToContext(ctx context.Context) context.Context {
	newCtx := context.WithValue(ctx, requestIdKey, newRequestId())
	newCtx = context.WithValue(ctx, requestTimestampKey, time.Now().Format(time.RFC3339))

	return newCtx
}

func AddRequestDetailsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// enrich context
		logger.Debug("adding context")
		ctx := addRequestDetailsToContext(r.Context())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
