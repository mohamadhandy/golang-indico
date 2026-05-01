package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang-indico/global"
	"golang-indico/internal/entity/web"
	httputils "golang-indico/internal/handler/http/utils"
	"golang-indico/internal/interfaces/ordering_interface"
)

type OrderHandler struct {
	orderService ordering_interface.OrderService
}

func NewOrderHandler(orderService ordering_interface.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// CreateOrder godoc
// @Summary      Create a new order
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        body  body      web.CreateOrderRequest  true  "Order payload"
// @Success      201   {object}  web.BaseResponse
// @Failure      400   {object}  web.BaseResponse
// @Failure      409   {object}  web.BaseResponse
// @Router       /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req web.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputils.ResponseError(c, http.StatusBadRequest, global.ErrInvalidRequest, err.Error())
		return
	}

	resp, err := h.orderService.CreateOrder(c.Request.Context(), req)
	if err != nil {
		switch err.Error() {
		case global.ErrOutOfStock:
			httputils.ResponseError(c, http.StatusConflict, global.ErrOutOfStock, "product is out of stock")
		case global.ErrProductNotFound:
			httputils.ResponseError(c, http.StatusNotFound, global.ErrProductNotFound, "product not found")
		default:
			httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		}
		return
	}

	httputils.ResponseCreated(c, resp)
}

// GetOrderByID godoc
// @Summary      Get order by ID
// @Tags         orders
// @Produce      json
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  web.BaseResponse
// @Failure      404  {object}  web.BaseResponse
// @Router       /orders/{id} [get]
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		httputils.ResponseError(c, http.StatusBadRequest, global.ErrInvalidRequest, "invalid order id")
		return
	}

	resp, err := h.orderService.GetOrderByID(c.Request.Context(), id)
	if err != nil {
		switch err.Error() {
		case global.ErrOrderNotFound:
			httputils.ResponseError(c, http.StatusNotFound, global.ErrOrderNotFound, "order not found")
		default:
			httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		}
		return
	}

	httputils.ResponseSuccess(c, resp)
}
