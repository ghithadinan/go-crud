// Package entity internal/entity/book.go
package entity

import (
	"time"
)

type Book struct {
	ID          string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Active      *bool     `json:"-" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BookResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func ToBookResponse(book *Book) BookResponse {
	layout := "2006-01-02 15:04:05"

	return BookResponse{
		ID:          book.ID,
		Name:        book.Name,
		Description: book.Description,
		CreatedAt:   book.CreatedAt.Format(layout),
		UpdatedAt:   book.UpdatedAt.Format(layout),
	}
}

func ToBookResponseList(books []Book) []BookResponse {
	result := make([]BookResponse, len(books))
	for i, b := range books {
		result[i] = ToBookResponse(&b)
	}
	return result
}
