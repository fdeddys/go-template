package iface

import (
	"context"
	"did-app/internal/dto"
	"did-app/internal/model"
)

type ProductIface interface {
	CreateProduct(ctx context.Context, req *dto.CreateProductRequest) (*model.Product, error)
	GetProductByID(ctx context.Context, id uint) (*model.Product, error)
	GetAllProducts(ctx context.Context) ([]model.Product, error)
	UpdateProduct(ctx context.Context, id uint, req *dto.UpdateProductRequest) (*model.Product, error)
	DeleteProduct(ctx context.Context, id uint) error
}
