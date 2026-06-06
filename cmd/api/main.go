package main

import (
	"log"

	"github.com/subkikadrawi/rodentina-backend-go.git/internal/bootstrap"
)

func main() {
	log.Println("rodentina api starting")
	cfg := bootstrap.LoadConfig()

	logger := bootstrap.InitLogger()
	_ = logger

	dbRegistry := bootstrap.InitDatabases(cfg)
	_ = dbRegistry

	jwtSvc := bootstrap.InitJWT(cfg)
	_ = jwtSvc

	app := bootstrap.NewFiber()

	bootstrap.RegisterRoutes(
		app,
		dbRegistry,
		jwtSvc,
	)

	app.Listen(":3000")
}
