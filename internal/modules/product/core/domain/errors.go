package domain

import "errors"

var ErrMoneyNegative = errors.New("money cannot be negative")
var ErrInvalidProductName = errors.New("product name cannot be empty")
var ErrPriceReductionNotAllowed = errors.New("price reduction is not allowed")
var ErrCreatedAtAlreadySet = errors.New("created at date is already set")
var ErrUpdatedAtBeforeCreatedAt = errors.New("updated at date cannot be before created at date")
