package http

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type EchoValidator struct {
	v *validator.Validate
}

func NewEchoValidator() echo.Validator {
	return &EchoValidator{v: validator.New()}
}

func (e *EchoValidator) Validate(i any) error {
	return e.v.Struct(i)
}
