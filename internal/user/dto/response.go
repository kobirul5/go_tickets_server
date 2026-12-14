package dto

type Response struct {
	ID        uint   `json:"id"`
	Name      string `json:"name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone" validate:"required,min=11"`
	Token     string `json:"token,omitempty"`
	CreatedAt string `json:"created_at"`
}
