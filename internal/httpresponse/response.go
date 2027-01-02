package httpresponse

import (
	"errors"
	"net/http"
	"reflect"

	"github.com/labstack/echo/v5"
)

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

type PageData[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

func NewPageData[T any](items []T, page, limit int, total int64) PageData[T] {
	if items == nil {
		items = make([]T, 0)
	}

	var totalPages int64
	if limit > 0 && total > 0 {
		totalPages = 1 + (total-1)/int64(limit)
	}

	return PageData[T]{
		Items: items,
		Pagination: Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}

func SendResponse(c *echo.Context, status int, message string, data any) error {
	if status == http.StatusNoContent {
		return c.NoContent(status)
	}

	if data != nil {
		value := reflect.ValueOf(data)
		if value.Kind() == reflect.Slice && value.IsNil() {
			data = reflect.MakeSlice(value.Type(), 0, 0).Interface()
		}
	}

	return c.JSON(status, Envelope{
		Success: status >= http.StatusOK && status < http.StatusMultipleChoices,
		Message: message,
		Data:    data,
	})
}

func Success(c *echo.Context, status int, message string, data any) error {
	return SuccessResponse(c, status, message, data)
}

func SuccessResponse(c *echo.Context, status int, message string, data any) error {
	return SendResponse(c, status, message, data)
}

func Error(c *echo.Context, status int, message string, data any) error {
	return ErrorResponse(c, status, message, data)
}

func ErrorResponse(c *echo.Context, status int, message string, data any) error {
	return SendResponse(c, status, message, data)
}

func EchoHTTPErrorHandler(c *echo.Context, err error) {
	status := http.StatusInternalServerError
	message := "Internal server error"
	var httpError *echo.HTTPError
	if errors.As(err, &httpError) {
		status = httpError.Code
		if status >= http.StatusInternalServerError {
			message = "Internal server error"
		} else if httpError.Message != "" {
			message = httpError.Message
		} else {
			message = http.StatusText(status)
		}
	} else {
		c.Logger().Error("unhandled HTTP error", "error", err)
	}

	if writeErr := Error(c, status, message, nil); writeErr != nil {
		c.Logger().Error("write HTTP error response", "error", writeErr)
	}
}
