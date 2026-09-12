package middleware

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

// middlewares are executed in supplied order
func ApplyMiddleware(handler http.Handler, middlewares ...Middleware) http.Handler {
	combinedHandler := handler

	for _, next := range slices.Backward(middlewares) {
		combinedHandler = next(combinedHandler)
	}

	return combinedHandler
}
