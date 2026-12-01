package httpx

import (
	"errors"
	"reflect"
	"strings"

	"github.com/dagim-mante/Clip-Sync/server/internal/apperr"
	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	v *validator.Validate
}

func NewCustomValidator() *CustomValidator {
	v := validator.New()

	// register fields by their JSON name not their go name
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})

	return &CustomValidator{v: v}
}

func (cv *CustomValidator) Validate(i any) error {
	err := cv.v.Struct(i)
	if err == nil {
		return nil
	}
	var valerrs validator.ValidationErrors
	if errors.As(err, &valerrs) {
		fields := make(map[string]string, len(valerrs))
		for _, fe := range valerrs {
			fields[fe.Field()] = fe.Tag()
		}
		return apperr.Validation(fields)
	}
	return apperr.BadRequest("invalid_body", "invalid_request")
}
