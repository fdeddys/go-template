package service

import (
	"context"
	"did-app/internal/dto"
	"did-app/internal/model"
	"did-app/internal/repository"
	"did-app/internal/service/iface"
	"errors"

	"gorm.io/gorm"
)

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) iface.ProductIface {
	return &productService{repo: repo}
}

func (p *productService) CreateProduct(ctx context.Context, req *dto.CreateProductRequest) (*model.Product, error) {
	product := &model.Product{
		Name:  req.Name,
		Price: req.Price,
	}

	err := p.repo.Create(ctx, product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (p *productService) GetProductByID(ctx context.Context, id uint) (*model.Product, error) {
	product, err := p.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return product, nil
}

func (p *productService) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	return p.repo.FindAll(ctx)
}

func (p *productService) UpdateProduct(ctx context.Context, id uint, req *dto.UpdateProductRequest) (*model.Product, error) {
	product, err := p.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	// if req.Price != 0 {
	// 	product.Price = req.Price
	// }

	err = p.repo.Update(ctx, product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) DeleteProduct(ctx context.Context, id uint) error {
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}

	return s.repo.Delete(ctx, id)
}
