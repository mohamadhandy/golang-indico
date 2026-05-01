package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang-indico/global"
	httputils "golang-indico/internal/handler/http/utils"
	"golang-indico/internal/interfaces/ordering_interface"
)

type ProductHandler struct {
	productService ordering_interface.ProductService
}

func NewProductHandler(productService ordering_interface.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	products, err := h.productService.ListProducts(c.Request.Context())
	if err != nil {
		httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		return
	}
	httputils.ResponseSuccess(c, products)
}
