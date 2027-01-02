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
		return httpresponse.Error(c, http.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, ErrInsufficientTickets):
		return httpresponse.Error(c, http.StatusConflict, "Not enough tickets available", nil)
	case errors.Is(err, ErrBookingTemporarilyUnavailable):
		return httpresponse.Error(c, http.StatusServiceUnavailable, "Booking is temporarily unavailable; please try again", nil)
	case errors.Is(err, ErrBookingNotFound):
		return httpresponse.Error(c, http.StatusNotFound, "Booking not found", nil)
	case errors.Is(err, ErrBookingNotCancellable):
		return httpresponse.Error(c, http.StatusConflict, "Booking cannot be cancelled", nil)
	case errors.Is(err, event.ErrEventNotFound):
		return httpresponse.Error(c, http.StatusNotFound, "Event not found", nil)
	default:
		c.Logger().Error("booking request failed", "method", c.Request().Method, "path", c.Path(), "error", err)
		return httpresponse.Error(c, http.StatusInternalServerError, "Unable to process booking request", nil)
	}
}

func (h *handler) Create(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return httpresponse.Error(c, http.StatusUnauthorized, "Authentication required", nil)
	}

	var req dto.CreateRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid JSON request body", nil)
	}
	if err := c.Validate(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Event ID and a positive ticket quantity are required", nil)
	}

	response, err := h.service.Create(c.Request().Context(), userID, req)
	if err != nil {
		return bookingErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusCreated, "Booking created successfully", response)
}

func (h *handler) GetMyBookings(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return httpresponse.Error(c, http.StatusUnauthorized, "Authentication required", nil)
	}

	response, err := h.service.GetByUserID(userID)
	if err != nil {
		return bookingErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusOK, "Bookings retrieved successfully", response)
}

func (h *handler) GetMyBookingByID(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return httpresponse.Error(c, http.StatusUnauthorized, "Authentication required", nil)
	}

	bookingID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookingID == 0 {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid booking ID", nil)
	}

	response, err := h.service.GetByUserIDAndID(userID, uint(bookingID))
	if err != nil {
		return bookingErrorResponse(c, err)
	}
	return httpresponse.Success(c, http.StatusOK, "Booking retrieved successfully", response)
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
	pageData := httpresponse.NewPageData(response.Data, response.Page, response.Limit, response.Total)
	return httpresponse.Success(c, http.StatusOK, "Bookings retrieved successfully", pageData)
}

func (h *handler) Delete(c *echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok || userID == 0 {
		return httpresponse.Error(c, http.StatusUnauthorized, "Authentication required", nil)
	}

	bookingID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookingID == 0 {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid booking ID", nil)
	}

	if err := h.service.CancelByUserID(userID, uint(bookingID)); err != nil {
		return bookingErrorResponse(c, err)
	}
	return httpresponse.Success(c, http.StatusNoContent, "Booking cancelled successfully", nil)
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
	return httpresponse.Error(c, http.StatusBadRequest, "Page and limit must be positive integers; limit cannot exceed 100", nil)
}
