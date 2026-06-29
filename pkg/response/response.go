package response

import (
	"github.com/gin-gonic/gin"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
)

type successBody struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type errorBody struct {
	Success bool                `json:"success"`
	Error   *apperrors.AppError `json:"error"`
}

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, successBody{Success: true, Data: data})
}

func SuccessMsg(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, successBody{Success: true, Message: message, Data: data})
}

func Error(c *gin.Context, err *apperrors.AppError) {
	c.JSON(err.HTTPStatus, errorBody{Success: false, Error: err})
}
