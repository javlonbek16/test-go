package config

import (
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// InitValidator - validatorni ishga tushirish
func InitValidator() {
	validate = validator.New()
}

// ValidateStruct - structni tekshirish funksiyasi
func ValidateStruct(data interface{}) error {
	return validate.Struct(data)
}
