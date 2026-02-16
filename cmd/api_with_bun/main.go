package main

import (
	"database/sql"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/adapters/in/http_fiber"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/adapters/out"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/usecases"
	"github.com/axeltaglia/hexagonal1/internal/server"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"os"
)

func main() {
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN("postgres://hexaserver1:hexaserver1@localhost:8123/hexaserver1?sslmode=disable")))
	db := bun.NewDB(sqldb, pgdialect.New())
	defer db.Close()

	logger := zerolog.Logger{}
	logger = logger.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	productRepository := out.NewPgBunRepository(db)
	createProductUseCase := usecases.NewCreateProductUseCase(productRepository)
	vld := validator.New()
	productCreateHdl := http_fiber.NewCreateProductHandler(logger, createProductUseCase, vld)
	srv := server.NewFiberServer(productCreateHdl)

	err := srv.Start()
	if err != nil {
		return
	}
}
