// Package service internal/service/book_service.go
package service

import (
	"data-hub/internal/entity"
	"data-hub/internal/repository"
)

type BookService struct {
	repo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) Create(book *entity.Book) error {
	return s.repo.Create(book)
}

func (s *BookService) GetAll() ([]entity.Book, error) {
	return s.repo.FindAll()
}

func (s *BookService) GetByID(id string) (*entity.Book, error) {
	return s.repo.FindByID(id)
}

func (s *BookService) Update(book *entity.Book) error {
	return s.repo.Update(book)
}

func (s *BookService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *BookService) GetByName(name string) (*entity.Book, error) {
	return s.repo.FindByName(name)
}

func (s *BookService) GetByNameId(name string, id string) (*entity.Book, error) {
	return s.repo.FindByNameId(name, id)
}
