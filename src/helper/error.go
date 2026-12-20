package helper

import (
	"errors"
	"fmt"
	"log"
	"net/http"
)

const defaultErrorMessage = "Terjadi kesalahan pada server"

// AppError adalah error yang membawa HTTP status code dan pesan response.
type AppError struct {
	Code    int
	Message string
	Errors  any
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}

	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) WithErr(err error) *AppError {
	e.Err = err
	return e
}

func (e *AppError) WithErrors(errs any) *AppError {
	e.Errors = errs
	return e
}

func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func BadRequest(message string) *AppError {
	return NewAppError(http.StatusBadRequest, message)
}

func NotFound(message string) *AppError {
	return NewAppError(http.StatusNotFound, message)
}

func Conflict(message string) *AppError {
	return NewAppError(http.StatusConflict, message)
}

func Unauthorized(message string) *AppError {
	return NewAppError(http.StatusUnauthorized, message)
}

func Forbidden(message string) *AppError {
	return NewAppError(http.StatusForbidden, message)
}

func Internal(message string) *AppError {
	return NewAppError(http.StatusInternalServerError, message)
}

func NotImplemented(feature string) *AppError {
	return NewAppError(http.StatusNotImplemented, fmt.Sprintf("Fitur %s belum diimplementasikan", feature))
}

func ValidationError(errs map[string]string) *AppError {
	return BadRequest("Validasi gagal").WithErrors(errs)
}

// ToAppError mengubah error menjadi *AppError; error lain dianggap 500 dengan pesan generik.
func ToAppError(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if !errors.As(err, &appErr) || appErr == nil {
		appErr = Internal(defaultErrorMessage).WithErr(err)
	}

	normalized := *appErr
	if normalized.Code == 0 {
		normalized.Code = http.StatusInternalServerError
	}
	if normalized.Message == "" {
		normalized.Message = defaultErrorMessage
	}

	if normalized.Code >= http.StatusInternalServerError {
		log.Printf("[ERROR] %v", &normalized)
	}

	return &normalized
}
