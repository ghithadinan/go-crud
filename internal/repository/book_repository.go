// Package repository internal/repository/book_repository.go
package repository

import "data-hub/internal/entity"

type BookRepository interface {
	Create(book *entity.Book) error
	FindAll() ([]entity.Book, error)
	FindByID(id string) (*entity.Book, error)
	Update(book *entity.Book) error
	Delete(id string) error
	FindByName(name string) (*entity.Book, error)
	FindByNameId(name string, id string) (*entity.Book, error)
}
