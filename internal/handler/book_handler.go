// Package handler internal/handler/book_handler.go
package handler

import (
	"data-hub/internal/entity"
	"data-hub/internal/handler/dto"
	"data-hub/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BookHandler struct {
	service *service.BookService
}

const resourceTitle = "Books"

func NewBookHandler(service *service.BookService) *BookHandler {
	return &BookHandler{service: service}
}

func (h *BookHandler) Create(c *gin.Context) {
	var req dto.BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("not correct "+resourceTitle+" request"))
		return
	}

	book := entity.Book{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.service.Create(&book); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse(entity.ToBookResponse(&book)))
}

func (h *BookHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse("not correct "+resourceTitle+" request"))
		return
	}

	book := entity.Book{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	}

	err := h.service.Update(&book)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}

	updatedBook, _ := h.service.GetByID(id)
	c.JSON(http.StatusOK, dto.SuccessResponse(entity.ToBookResponse(updatedBook)))
}

func (h *BookHandler) GetAll(c *gin.Context) {
	data, _ := h.service.GetAll()
	c.JSON(http.StatusOK, dto.SuccessResponse(entity.ToBookResponseList(data)))
}

func (h *BookHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
		return
	}
	c.JSON(http.StatusOK, dto.SuccessResponse(entity.ToBookResponse(data)))
}

func (h *BookHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.service.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}
	c.Status(http.StatusNoContent)
}
