package main

import (
	"os"

	"github.com/axeltaglia/hexagonal1/internal/modules/product/adapters/in/http_fiber"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/adapters/out"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/usecases"
	"github.com/axeltaglia/hexagonal1/internal/server"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// DSN - keep sslmode=disable for local dev as before
	dsn := "postgres://hexaserver1:hexaserver1@localhost:8123/hexaserver1?sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	// Close underlying sql.DB when application exits
	sqlDB, err := db.DB()
	if err == nil {
		defer sqlDB.Close()
	}

	logger := zerolog.Logger{}
	logger = logger.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	productRepository := out.NewPgGormRepository(db)
	createProductUseCase := usecases.NewCreateProductUseCase(productRepository)
	vld := validator.New()
	productCreateHdl := http_fiber.NewCreateProductHandler(logger, createProductUseCase, vld)
	srv := server.NewFiberServer(productCreateHdl)

	err = srv.Start()
	if err != nil {
		return
	}
}
