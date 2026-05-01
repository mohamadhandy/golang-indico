package v1

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"golang-indico/global"
	httputils "golang-indico/internal/handler/http/utils"
	"golang-indico/internal/entity/web"
	"golang-indico/internal/interfaces/settlement_interface"
)

type JobHandler struct {
	settlementSvc settlement_interface.SettlementService
}

func NewJobHandler(settlementSvc settlement_interface.SettlementService) *JobHandler {
	return &JobHandler{settlementSvc: settlementSvc}
}

func (h *JobHandler) CreateSettlementJob(c *gin.Context) {
	var req web.CreateSettlementJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputils.ResponseError(c, http.StatusBadRequest, global.ErrInvalidRequest, err.Error())
		return
	}

	resp, err := h.settlementSvc.EnqueueJob(c.Request.Context(), req)
	if err != nil {
		switch err.Error() {
		case global.ErrInvalidRequest + ": invalid from date",
			global.ErrInvalidRequest + ": invalid to date":
			httputils.ResponseError(c, http.StatusBadRequest, global.ErrInvalidRequest, err.Error())
		default:
			httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		}
		return
	}

	c.JSON(http.StatusAccepted, web.BaseResponse{
		Code:    "SUCCESS",
		Message: "job queued",
		Data:    resp,
	})
}

func (h *JobHandler) GetJob(c *gin.Context) {
	id := c.Param("id")
	resp, err := h.settlementSvc.GetJob(c.Request.Context(), id)
	if err != nil {
		switch err.Error() {
		case global.ErrJobNotFound:
			httputils.ResponseError(c, http.StatusNotFound, global.ErrJobNotFound, "job not found")
		default:
			httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		}
		return
	}
	httputils.ResponseSuccess(c, resp)
}

func (h *JobHandler) CancelJob(c *gin.Context) {
	id := c.Param("id")
	if err := h.settlementSvc.CancelJob(c.Request.Context(), id); err != nil {
		switch err.Error() {
		case global.ErrJobNotFound:
			httputils.ResponseError(c, http.StatusNotFound, global.ErrJobNotFound, "job not found")
		default:
			httputils.ResponseError(c, http.StatusInternalServerError, global.ErrInternalServer, err.Error())
		}
		return
	}
	httputils.ResponseSuccess(c, gin.H{"message": "cancel requested"})
}

func (h *JobHandler) DownloadCSV(c *gin.Context) {
	file := c.Param("file")
	// Sanitize: only allow <job_id>.csv filenames, no path traversal
	base := filepath.Base(file)
	path := filepath.Join("/tmp/settlements", base)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		httputils.ResponseError(c, http.StatusNotFound, global.ErrJobNotFound, "file not found")
		return
	}
	c.FileAttachment(path, base)
}
