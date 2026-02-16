package http_fiber

import (
	"errors"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/in"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/usecases"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
)

type CreateProductHandler struct {
	lg  zerolog.Logger
	uc  in.ICreateProductUseCase
	vld *validator.Validate
}

type CreateProductRequest struct {
	Name  string `json:"name" validate:"required"`
	Price int64  `json:"price" validate:"required"`
}

type CreateProductResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price string `json:"price"`
}

func (h *CreateProductHandler) Handle(ctx fiber.Ctx) error {
	logger := h.lg.With().Str("sub-logger", "handle").Logger()
	logger.Info().Msg("Handling request")

	// Bind and validate request
	req := CreateProductRequest{}
	err := ctx.Bind().JSON(&req)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to bind request")
		_ = ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request payload",
		})
		return nil
	}

	// Validate request
	err = h.vld.Struct(req)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to validate request")
		_ = ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
		return nil
	}

	dto := in.CreateProductDTO{
		Name:  req.Name,
		Price: req.Price,
	}

	// Execute use case
	product, err := h.uc.Execute(ctx.Context(), dto)

	// Handle use case errors
	if err != nil {
		logger.Error().Err(err).Msg("Failed to execute use case")
		if errors.Is(err, usecases.ErrProductAlreadyExists) {
			ctx.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "product already exists",
			})
			return nil
		}

		if errors.Is(err, usecases.ErrInvalidProductData) {
			ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid product data",
			})
			return nil
		}

		_ = ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
		return err
	}

	// Return response
	price := product.GetPrice()
	_ = ctx.Status(fiber.StatusCreated).JSON(CreateProductResponse{
		ID:    product.GetID().String(),
		Name:  product.GetName().String(),
		Price: price.ToString(),
	})
	return nil
}

func NewCreateProductHandler(lg zerolog.Logger, uc in.ICreateProductUseCase, vld *validator.Validate) CreateProductHandler {
	return CreateProductHandler{
		lg:  lg.With().Str("logger", "CreateProductHandler").Logger(),
		uc:  uc,
		vld: vld,
	}
}
