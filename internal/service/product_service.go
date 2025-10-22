package service

import (
	"github.com/PatEche/BSMART-API/internal/model"
	"github.com/PatEche/BSMART-API/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{
		store: s,
	}
}

func (s *Service) GetAll() ([]*model.Product, error) {
	return s.store.GetAll()

}

func (s *Service) GetByID(id int) (*model.Product, error) {
	return s.store.GetByID(id)

}

func (s *Service) Create(product *model.Product) (*model.Product, error) {
	return s.store.Create(product)
}

func (s *Service) Update(id int, product *model.Product) (*model.Product, error) {
	return s.store.Update(id, product)
}

func (s *Service) Delete(id int) error {
	return s.store.Delete(id)
}
