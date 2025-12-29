package dto

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorMessage struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

func BindAndValidate(c *gin.Context, req interface{}) ([]ErrorMessage, error) {
	if err := c.ShouldBindJSON(req); err != nil {
		var errs []ErrorMessage

		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			for _, fe := range ve {
				errs = append(errs, ErrorMessage{
					Key:     strings.ToLower(fe.Field()),
					Message: fmt.Sprintf("Field validation failed on '%s' tag", fe.Tag()),
				})
			}
			return errs, err
		}

		errs = append(errs, ErrorMessage{
			Key:     "body",
			Message: err.Error(),
		})
		return errs, err
	}
	return nil, nil
}
