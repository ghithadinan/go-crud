package bootstrap

import (
	"data-hub/internal/handler"
	"data-hub/internal/repository"
	"data-hub/internal/service"

	"gorm.io/gorm"
)

func BookHandler(db *gorm.DB) *handler.BookHandler {
	bookRepo := repository.NewBookGormRepository(db)
	bookService := service.NewBookService(bookRepo)
	return handler.NewBookHandler(bookService)
}
