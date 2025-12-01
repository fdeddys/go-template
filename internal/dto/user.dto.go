package dto

type CreateUserRequest struct {
	Name   string `json:"name" binding:"required,min=3,max=255"`
	Email  string `json:"email" binding:"required,email"`
	Age    int    `json:"age" binding:"required,gte=0,lte=150"`
	Active bool   `json:"active"`
}

type UpdateUserRequest struct {
	Name   string `json:"name" binding:"omitempty,min=3,max=255"`
	Email  string `json:"email" binding:"omitempty,email"`
	Age    int    `json:"age" binding:"omitempty,gte=0,lte=150"`
	Active *bool  `json:"active"`
}
