package user

import (
	"errors"
	"gotickets/internal/domain/user/dto"
	"gotickets/internal/httpresponse"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) CreateUser(c *echo.Context) error {

	var req dto.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid JSON request body", nil)
	}

	if err := c.Validate(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Name, email, phone, and password are required with valid formats", nil)
	}

	response, err := h.service.CreateUser(req)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			return httpresponse.Error(c, http.StatusConflict, "Email is already registered", nil)
		}
		if errors.Is(err, ErrPhoneAlreadyExists) {
			return httpresponse.Error(c, http.StatusConflict, "Phone number is already registered", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "Unable to create user", nil)
	}

	return httpresponse.Success(c, http.StatusCreated, "User created successfully", response)

}

func (h *handler) Login(c *echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid JSON request body", nil)
	}

	if err := c.Validate(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Email and password are required with valid formats", nil)
	}

	response, err := h.service.Login(req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return httpresponse.Error(c, http.StatusUnauthorized, "Invalid email or password", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "Unable to login", nil)
	}

	return httpresponse.Success(c, http.StatusOK, "Login successful", response)
}

func (h *handler) GetUser(c *echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid user ID", nil)
	}

	response, err := h.service.GetUser(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpresponse.Error(c, http.StatusNotFound, "User not found", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "Unable to retrieve user", nil)
	}

	return httpresponse.Success(c, http.StatusOK, "User retrieved successfully", response)
}

func (h *handler) GetMe(c *echo.Context) error {
	id, ok := c.Get("user_id").(uint)
	if !ok || id == 0 {
		return httpresponse.Error(c, http.StatusUnauthorized, "Invalid authentication context", nil)
	}

	response, err := h.service.GetUser(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpresponse.Error(c, http.StatusNotFound, "User not found", nil)
		}
		return httpresponse.Error(c, http.StatusInternalServerError, "Unable to retrieve user", nil)
	}

	return httpresponse.Success(c, http.StatusOK, "User profile retrieved successfully", response)
}

func (h *handler) UpdateUser(c *echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid user ID", nil)
	}

	var req dto.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Invalid JSON request body", nil)
	}
	if err := c.Validate(&req); err != nil {
		return httpresponse.Error(c, http.StatusBadRequest, "Name, email, phone, and current password are required with valid formats", nil)
	}

	response, err := h.service.UpdateUser(uint(id), req)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return httpresponse.Error(c, http.StatusNotFound, "User not found", nil)
		case errors.Is(err, ErrInvalidCurrentPassword):
			return httpresponse.Error(c, http.StatusUnauthorized, "Current password is incorrect", nil)
		case errors.Is(err, ErrEmailAlreadyExists):
			return httpresponse.Error(c, http.StatusConflict, "Email is already registered", nil)
		case errors.Is(err, ErrPhoneAlreadyExists):
			return httpresponse.Error(c, http.StatusConflict, "Phone number is already registered", nil)
		default:
			return httpresponse.Error(c, http.StatusInternalServerError, "Unable to update user", nil)
		}
	}

	return httpresponse.Success(c, http.StatusOK, "User updated successfully", response)
}
