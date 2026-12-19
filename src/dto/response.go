package dto

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

type PaginatedResponse[T any] struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    []T            `json:"data"`
	Meta    PaginationMeta `json:"meta"`
}

func SendSuccessfulResponse(message string, data any) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func SendErrorResponse(message string, errors any) Response {
	return Response{
		Success: false,
		Message: message,
		Errors:  errors,
	}
}

func SendPaginatedResponse[T any](message string, data []T, meta PaginationMeta) PaginatedResponse[T] {
	return PaginatedResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
}
