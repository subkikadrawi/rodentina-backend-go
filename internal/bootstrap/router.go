package bootstrap

import "net/http"

func SetupRouter() http.Handler {
	// TODO: setup routes
	return http.NewServeMux()
}
