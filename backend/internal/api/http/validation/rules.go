package validation

import (
	"subtrack/pkg/validate"
	"time"

	"github.com/go-playground/validator/v10"
)

func (v *Validator) registerRules() {
	must := func(tag string, fn validator.Func) {
		if err := v.engine.RegisterValidation(tag, fn); err != nil {
			panic("validation: " + tag + ": " + err.Error())
		}
	}
	must("date_only", func(fl validator.FieldLevel) bool {
		_, err := time.Parse(time.DateOnly, fl.Field().String())
		return err == nil
	})
	must("max_bytes_72", func(fl validator.FieldLevel) bool {
		return !validate.PasswordTooLong(fl.Field().String())
	})
}

func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Обязательное поле"
	case "email":
		return "Некорректный адрес почты"
	case "date_only":
		return "Формат даты: YYYY-MM-DD"
	case "max_bytes_72":
		return "Пароль должен содержать до 72 байт"
	case "min":
		return "Значение меньше допустимого (" + fe.Param() + ")"
	case "max":
		return "Значение больше допустимого (" + fe.Param() + ")"
	case "len":
		return "Длина должна быть ровно " + fe.Param()
	case "numeric":
		return "Допустимы только цифры"
	default:
		return "Некорректное значение"
	}
}
