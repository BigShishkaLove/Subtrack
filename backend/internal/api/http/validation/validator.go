package validation

import (
	"errors"
	"reflect"
	"strings"
	"subtrack/internal/api/http/httperr"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Validator struct{ engine *validator.Validate }

var (
	installOnce sync.Once
	installed   *Validator
)

func Install() *Validator {
	installOnce.Do(func() {
		installed = New()
		binding.Validator = installed
	})
	return installed
}

func New() *Validator {
	v := &Validator{engine: validator.New(validator.WithRequiredStructEnabled())}
	v.engine.SetTagName("binding")
	v.engine.RegisterTagNameFunc(func(f reflect.StructField) string {
		for _, tag := range [...]string{"uri", "form", "json"} {
			name := strings.SplitN(f.Tag.Get(tag), ",", 2)[0]
			if name != "" && name != "-" {
				return name
			}
		}
		return ""
	})
	v.registerRules()
	return v
}

func (v *Validator) ValidateStruct(obj any) error {
	if obj == nil {
		return nil
	}
	rv := reflect.ValueOf(obj)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}
	err := v.engine.Struct(rv.Interface())
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		fields := make(map[string]string, len(ve))
		for _, fe := range ve {
			if _, ok := fields[fe.Field()]; !ok {
				fields[fe.Field()] = messageFor(fe)
			}
		}
		return httperr.Validation(fields)
	}
	return err
}

func (v *Validator) Engine() any { return v.engine }
