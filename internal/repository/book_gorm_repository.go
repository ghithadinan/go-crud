// Package repository internal/repository/book_gorm_repository.go
package repository

import (
	"data-hub/internal/entity"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type BookGormRepository struct {
	db *gorm.DB
}

func NewBookGormRepository(db *gorm.DB) BookRepository {
	return &BookGormRepository{db: db}
}

func (r *BookGormRepository) FindByNameId(name string, id string) (*entity.Book, error) {
	var book entity.Book
	err := r.db.Where("LOWER(name) = ?", strings.ToLower(name)).
		Where("active = ?", true).
		Where("id != ?", id).First(&book).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &book, nil
}

func (r *BookGormRepository) FindByName(name string) (*entity.Book, error) {
	var book entity.Book
	err := r.db.
		Where("LOWER(name) = ?", strings.ToLower(name)).
		Where("active = ?", true).
		First(&book).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &book, nil
}

func (r *BookGormRepository) Create(book *entity.Book) error {
	return r.db.Create(book).Error
}

func (r *BookGormRepository) FindAll() ([]entity.Book, error) {
	var books []entity.Book
	err := r.db.Order("created_at desc").
		Where("active = ?", true).
		Find(&books).Error
	return books, err
}

func (r *BookGormRepository) FindByID(id string) (*entity.Book, error) {
	var book entity.Book
	err := r.db.
		Where("id = ? AND active = ?", id, true).
		First(&book).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &book, err
}

func (r *BookGormRepository) Update(book *entity.Book) error {
	result := r.db.Model(&entity.Book{}).
		Where("id = ?", book.ID).
		Updates(map[string]interface{}{
			"name":        book.Name,
			"description": book.Description,
			"updated_at":  time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *BookGormRepository) Delete(id string) error {
	byID, err := r.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return gorm.ErrRecordNotFound
		}
		return err
	}

	return r.db.Model(byID).Updates(map[string]interface{}{
		"updated_at": time.Now(),
		"active":     false,
	}).Error
}
