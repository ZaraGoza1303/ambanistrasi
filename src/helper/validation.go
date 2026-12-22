package helper

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var initValidatorOnce sync.Once

// InitValidator memakai nama field dari tag json/form pada pesan validasi.
func InitValidator() {
	initValidatorOnce.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}

		v.SetTagName("binding")
		v.RegisterTagNameFunc(validationFieldName)
	})
}

func validationFieldName(fld reflect.StructField) string {
	name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
	if name == "" || name == "-" {
		name = strings.SplitN(fld.Tag.Get("form"), ",", 2)[0]
	}

	if name == "-" {
		return ""
	}

	return name
}

func BindJSON(c *gin.Context, dst any) error {
	InitValidator()

	if err := c.ShouldBindJSON(dst); err != nil {
		return toBindingError(err)
	}

	return nil
}

func BindForm(c *gin.Context, dst any) error {
	InitValidator()

	if err := c.ShouldBind(dst); err != nil {
		return toBindingError(err)
	}

	return nil
}

func BindQuery(c *gin.Context, dst any) error {
	InitValidator()

	if err := c.ShouldBindQuery(dst); err != nil {
		return toBindingError(err)
	}

	return nil
}

func toBindingError(err error) error {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return ValidationError(formatValidationErrors(validationErrs))
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return BadRequest(fmt.Sprintf("Tipe data field %s tidak valid", typeErr.Field))
	}

	if errors.Is(err, io.EOF) {
		return BadRequest("Request body tidak boleh kosong")
	}

	if errors.Is(err, io.ErrUnexpectedEOF) {
		return BadRequest("Format request body tidak valid")
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return BadRequest("Ukuran request body terlalu besar")
	}

	return BadRequest("Format request tidak valid")
}

func formatValidationErrors(errs validator.ValidationErrors) map[string]string {
	result := make(map[string]string, len(errs))

	for _, fieldErr := range errs {
		result[fieldErr.Field()] = translateValidationError(fieldErr)
	}

	return result
}

func translateValidationError(fieldErr validator.FieldError) string {
	field := fieldErr.Field()

	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("Field %s wajib diisi", field)
	case "email":
		return fmt.Sprintf("Format %s tidak valid", field)
	case "uuid":
		return fmt.Sprintf("Format %s harus UUID yang valid", field)
	case "min":
		if fieldErr.Kind() == reflect.String {
			return fmt.Sprintf("%s minimal %s karakter", field, fieldErr.Param())
		}
		return fmt.Sprintf("%s minimal %s", field, fieldErr.Param())
	case "max":
		if fieldErr.Kind() == reflect.String {
			return fmt.Sprintf("%s maksimal %s karakter", field, fieldErr.Param())
		}
		return fmt.Sprintf("%s maksimal %s", field, fieldErr.Param())
	case "gte":
		return fmt.Sprintf("%s minimal %s", field, fieldErr.Param())
	case "gt":
		return fmt.Sprintf("%s harus lebih besar dari %s", field, fieldErr.Param())
	case "lte":
		return fmt.Sprintf("%s maksimal %s", field, fieldErr.Param())
	case "lt":
		return fmt.Sprintf("%s harus lebih kecil dari %s", field, fieldErr.Param())
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", field, strings.ReplaceAll(fieldErr.Param(), " ", ", "))
	case "datetime":
		return fmt.Sprintf("Format %s harus %s", field, fieldErr.Param())
	case "url":
		return fmt.Sprintf("Format %s harus URL yang valid", field)
	case "numeric":
		return fmt.Sprintf("%s harus berupa angka", field)
	default:
		return fmt.Sprintf("Field %s tidak valid", field)
	}
}
