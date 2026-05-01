package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang-indico/internal/entity/web"
)

func ResponseSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, web.BaseResponse{
		Code:    "SUCCESS",
		Message: "OK",
		Data:    data,
	})
}

func ResponseCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, web.BaseResponse{
		Code:    "SUCCESS",
		Message: "Created",
		Data:    data,
	})
}

func ResponseError(c *gin.Context, statusCode int, code string, message string) {
	c.JSON(statusCode, web.BaseResponse{
		Code:    code,
		Message: message,
	})
}
