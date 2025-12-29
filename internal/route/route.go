// Package route internal/route/route.go
package route

import (
	"data-hub/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterBook(r *gin.Engine, h *handler.BookHandler) {
	book := r.Group("/books")
	{
		book.POST("", h.Create)
		book.PUT("/:id", h.Update)
		book.GET("/:id", h.GetByID)
		book.DELETE("/:id", h.Delete)
		book.GET("", h.GetAll)
	}
}
