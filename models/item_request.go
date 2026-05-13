package models

import "github.com/go-playground/validator/v10"

type ItemRequest struct {
	Name     string  `json:"name" validate:"required"`
	Price    float64 `json:"price" validate:"required,gt=0"`
	Quantity int     `json:"quantity" validate:"required,gte=0"`
}

func (itemReq *ItemRequest) ValidateStruct() []*ErrorResponse {
	validate := validator.New()
	err := validate.Struct(itemReq)
	if err != nil {
		var errors []*ErrorResponse
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, &ErrorResponse{
				ErrorMessage: err.Error(),
				Field:        err.Field(),
			})
		}
		return errors
	}
	return nil
}
