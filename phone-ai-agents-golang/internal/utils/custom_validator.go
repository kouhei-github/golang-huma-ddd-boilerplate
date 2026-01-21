package utils

import "github.com/go-playground/validator/v10"

func CustomValidator(value any) error {
	validate := validator.New()
	if err := validate.Struct(value); err != nil {
		return UnprocessableEntityError(err.Error())
	}
	return nil
}
