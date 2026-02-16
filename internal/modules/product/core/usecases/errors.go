package usecases

import "errors"

var ErrInvalidProductData = errors.New("invalid product data")
var ErrProductAlreadyExists = errors.New("product already exists")
