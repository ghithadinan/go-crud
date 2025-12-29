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

	errs, err := dto.BindAndValidate(c, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponseWithData("not correct "+resourceTitle+" request", errs))
		return
	}

	data, err := h.service.GetByName(req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}
	if data != nil {
		c.JSON(http.StatusConflict, dto.ErrorResponse(resourceTitle+" "+req.Name+" already exists"))
		return
	}

	if err := h.service.Create(&entity.Book{
		Name:        req.Name,
		Description: req.Description,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse())
}

func (h *BookHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.BookRequest
	errs, err := dto.BindAndValidate(c, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponseWithData("not correct "+resourceTitle+" request", errs))
		return
	}

	data, err := h.service.GetByNameId(req.Name, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}
	if data != nil {
		c.JSON(http.StatusConflict, dto.ErrorResponse(resourceTitle+" "+req.Name+" already exists"))
		return
	}

	err = h.service.Update(&entity.Book{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse())
}

func (h *BookHandler) GetAll(c *gin.Context) {
	data, _ := h.service.GetAll()
	c.JSON(http.StatusOK, dto.SuccessWithDataResponse(entity.ToBookResponseList(data)))
}

func (h *BookHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
			return
		}
		c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
		return
	}
	c.JSON(http.StatusOK, dto.SuccessWithDataResponse(entity.ToBookResponse(data)))
}

func (h *BookHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.service.Delete(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse(resourceTitle+" not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse("internal server error"))
		return
	}
	c.Status(http.StatusNoContent)
}
