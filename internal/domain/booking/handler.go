package booking

import (
	"errors"
	"gotickets/internal/domain/booking/dto"
	"gotickets/internal/domain/event"
	"gotickets/internal/httpresponse"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{service: service}
}

func bookingErrorResponse(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrInvalidBookingDetails), errors.Is(err, ErrInvalidEventPrice):
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
	case errors.Is(err, ErrInsufficientTickets):
		return c.JSON(http.StatusConflict, httpresponse.Error{
			Code:    http.StatusConflict,
			Message: "Not enough tickets available",
		})
	case errors.Is(err, ErrBookingTemporarilyUnavailable):
		return c.JSON(http.StatusServiceUnavailable, httpresponse.Error{
			Code:    http.StatusServiceUnavailable,
			Message: "Booking is temporarily unavailable; please try again",
		})
	case errors.Is(err, ErrBookingNotFound):
		return c.JSON(http.StatusNotFound, httpresponse.Error{
			Code:    http.StatusNotFound,
			Message: "Booking not found",
		})
	case errors.Is(err, ErrBookingNotCancellable):
		return c.JSON(http.StatusConflict, httpresponse.Error{
			Code:    http.StatusConflict,
			Message: "Booking cannot be cancelled",
		})
	case errors.Is(err, event.ErrEventNotFound):
		return c.JSON(http.StatusNotFound, httpresponse.Error{
			Code:    http.StatusNotFound,
			Message: "Event not found",
		})
	default:
		c.Logger().Error("booking request failed", "method", c.Request().Method, "path", c.Path(), "error", err)
		return c.JSON(http.StatusInternalServerError, httpresponse.Error{
			Code:    http.StatusInternalServerError,
			Message: "Unable to process booking request",
		})
	}
}

func (h *handler) Create(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Authentication required",
		})
	}

	var req dto.CreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid JSON request body",
		})
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Event ID and a positive ticket quantity are required",
		})
	}

	response, err := h.service.Create(c.Request().Context(), userID, req)
	if err != nil {
		return bookingErrorResponse(c, err)
	}

	return c.JSON(http.StatusCreated, response)
}

func (h *handler) GetMyBookings(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Authentication required",
		})
	}

	response, err := h.service.GetByUserID(userID)
	if err != nil {
		return bookingErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, response)
}

func (h *handler) GetMyBookingByID(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Authentication required",
		})
	}

	bookingID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookingID == 0 {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid booking ID",
		})
	}

	response, err := h.service.GetByUserIDAndID(userID, uint(bookingID))
	if err != nil {
		return bookingErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, response)
}

func (h *handler) GetAll(c *echo.Context) error {
	page, err := paginationQuery(c, "page", 1)
	if err != nil {
		return invalidPaginationResponse(c)
	}
	limit, err := paginationQuery(c, "limit", 10)
	if err != nil || limit > 100 || page-1 > int(^uint(0)>>1)/limit {
		return invalidPaginationResponse(c)
	}

	response, err := h.service.GetAll(page, limit)
	if err != nil {
		return bookingErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, response)
}

func (h *handler) Delete(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error{
			Code:    http.StatusUnauthorized,
			Message: "Authentication required",
		})
	}

	bookingID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookingID == 0 {
		return c.JSON(http.StatusBadRequest, httpresponse.Error{
			Code:    http.StatusBadRequest,
			Message: "Invalid booking ID",
		})
	}

	if err := h.service.CancelByUserID(userID, uint(bookingID)); err != nil {
		return bookingErrorResponse(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func paginationQuery(c *echo.Context, name string, defaultValue int) (int, error) {
	value := c.QueryParam(name)
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("pagination values must be positive integers")
	}
	return parsed, nil
}

func invalidPaginationResponse(c *echo.Context) error {
	return c.JSON(http.StatusBadRequest, httpresponse.Error{
		Code:    http.StatusBadRequest,
		Message: "Page and limit must be positive integers; limit cannot exceed 100",
	})
}
