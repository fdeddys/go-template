package dto

type CreateProductRequest struct {
	Name  string `json:"name" binding:"required,min=1,max=255"`
	Price int    `json:"price" binding:"required,gte=0"`
}

type UpdateProductRequest struct {
	Name  string `json:"name" binding:"omitempty,min=1,max=255"`
	Price int    `json:"price" binding:"omitempty,gte=0"`
}
