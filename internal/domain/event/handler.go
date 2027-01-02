package event

import (
	"errors"
	"gotickets/internal/domain/event/dto"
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

func eventErrorResponse(c *echo.Context, err error) error {
	if errors.Is(err, ErrEventNotFound) {
		return httpresponse.Error(c, http.StatusNotFound, "Event not found", nil)
	}
	if errors.Is(err, ErrNoUpdateFields) {
		return httpresponse.Error(c, http.StatusBadRequest, "At least one event field must be provided", nil)
	}

	c.Logger().Error("event request failed", "method", c.Request().Method, "path", c.Path(), "error", err)
	return httpresponse.Error(c, http.StatusInternalServerError, "Something went wrong", nil)
}

func eventIDParam(c *echo.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func invalidEventIDResponse(c *echo.Context) error {
	return httpresponse.Error(c, http.StatusBadRequest, "Invalid event ID", nil)
}

func invalidEventRequestResponse(c *echo.Context, message string, err error) error {
	return httpresponse.Error(c, http.StatusBadRequest, message, nil)
}

func (h *handler) Create(c *echo.Context) error {
	var req dto.CreateRequest
	if err := c.Bind(&req); err != nil {
		return invalidEventRequestResponse(c, "Invalid JSON request body", err)
	}

	if err := c.Validate(&req); err != nil {
		return invalidEventRequestResponse(c, "Invalid event details", err)
	}

	response, err := h.service.Create(req)
	if err != nil {
		return eventErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusCreated, "Event created successfully", response)
}

func (h *handler) GetAll(c *echo.Context) error {
	page, err := paginationQuery(c, "page", 1)
	if err != nil {
		return invalidPaginationResponse(c)
	}
	limit, err := paginationQuery(c, "limit", 10)
	if err != nil || limit > 100 {
		return invalidPaginationResponse(c)
	}
	if page-1 > int(^uint(0)>>1)/limit {
		return invalidPaginationResponse(c)
	}

	response, err := h.service.GetAll(page, limit)
	if err != nil {
		return eventErrorResponse(c, err)
	}

	pageData := httpresponse.NewPageData(response.Data, response.Page, response.Limit, response.Total)
	return httpresponse.Success(c, http.StatusOK, "Events retrieved successfully", pageData)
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

func (h *handler) GetByID(c *echo.Context) error {
	eventID, ok := eventIDParam(c)
	if !ok {
		return invalidEventIDResponse(c)
	}

	response, err := h.service.GetByID(eventID)
	if err != nil {
		return eventErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusOK, "Event retrieved successfully", response)
}

func (h *handler) Update(c *echo.Context) error {
	eventID, ok := eventIDParam(c)
	if !ok {
		return invalidEventIDResponse(c)
	}

	var req dto.UpdateRequest
	if err := c.Bind(&req); err != nil {
		return invalidEventRequestResponse(c, "Invalid JSON request body", err)
	}

	if err := c.Validate(&req); err != nil {
		return invalidEventRequestResponse(c, "Invalid event details", err)
	}

	response, err := h.service.Update(eventID, req)
	if err != nil {
		return eventErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusOK, "Event updated successfully", response)
}

func (h *handler) Delete(c *echo.Context) error {
	eventID, ok := eventIDParam(c)
	if !ok {
		return invalidEventIDResponse(c)
	}

	if err := h.service.Delete(eventID); err != nil {
		return eventErrorResponse(c, err)
	}

	return httpresponse.Success(c, http.StatusNoContent, "Event deleted successfully", nil)
}
