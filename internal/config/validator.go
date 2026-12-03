package config

import "github.com/go-playground/validator/v10"

var Validate = validator.New()

// ValidatorInit initializes custom validation functions for the validator instance
// It registers a custom validation function for the "numericstr" tag, which checks if a string consists only of numeric characters
// For example "12345" would pass the validation, while "123a45" would fail
func ValidatorInit() {
	Validate.RegisterValidation("numericstr", func(fl validator.FieldLevel) bool {
		str := fl.Field().String()
		for _, ch := range str {
			if ch < '0' || ch > '9' {
				return false
			}
		}

		return true
	})
}
