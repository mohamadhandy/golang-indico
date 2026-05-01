package v1

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, orderHandler *OrderHandler, productHandler *ProductHandler, jobHandler *JobHandler) {
	v1 := r.Group("/api/v1")
	{
		orders := v1.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("/:id", orderHandler.GetOrderByID)
		}

		products := v1.Group("/products")
		{
			products.GET("", productHandler.ListProducts)
		}

		jobs := v1.Group("/jobs")
		{
			jobs.POST("/settlement", jobHandler.CreateSettlementJob)
			jobs.GET("/:id", jobHandler.GetJob)
			jobs.POST("/:id/cancel", jobHandler.CancelJob)
		}
	}

	// CSV download — outside /api/v1 for clean URL
	r.GET("/downloads/:file", jobHandler.DownloadCSV)
}
