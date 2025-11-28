package helpers

import (
	"github.com/go-playground/validator/v10"
	"time"
)

var Validate *validator.Validate

// custom validation untuk format YYYY-MM-DD
func init() {
	Validate = validator.New()
	Validate.RegisterValidation("dateDDMMYYYY", func(fl validator.FieldLevel) bool {
		_, err := time.Parse("02-01-2006", fl.Field().String())
		return err == nil
	})
}
