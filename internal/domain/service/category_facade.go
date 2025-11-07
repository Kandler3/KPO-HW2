package service

import (
	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/repository"

	"github.com/google/uuid"
)

type CategoryFacade struct{ repos repository.StorageProvider }

func NewCategoryFacade(p repository.StorageProvider) *CategoryFacade {
	return &CategoryFacade{repos: p}
}

func (f *CategoryFacade) Create(c *entity.Category) error { return f.repos.Categories().Create(c) }
func (f *CategoryFacade) Update(c *entity.Category) error { return f.repos.Categories().Update(c) }
func (f *CategoryFacade) Delete(id uuid.UUID) error       { return f.repos.Categories().Delete(id) }
func (f *CategoryFacade) GetByID(id uuid.UUID) (*entity.Category, bool, error) {
	return f.repos.Categories().GetByID(id)
}
func (f *CategoryFacade) List() ([]*entity.Category, error) { return f.repos.Categories().List() }
