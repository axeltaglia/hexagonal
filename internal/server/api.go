package server

import (
	"fmt"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/adapters/in/http_fiber"
	"github.com/gofiber/fiber/v3"
)

type FiberServer struct {
	productCreateHdl http_fiber.CreateProductHandler
}

func (s *FiberServer) Start() error {
	app := fiber.New()

	app.Post("/products", s.productCreateHdl.Handle)

	fmt.Println("Server started on port 8080")
	err := app.Listen(":8080")
	if err != nil {
		fmt.Println("error starting server")
		return err
	}

	return nil
}

func NewFiberServer(productCreateHdl http_fiber.CreateProductHandler) *FiberServer {
	return &FiberServer{
		productCreateHdl: productCreateHdl,
	}
}
