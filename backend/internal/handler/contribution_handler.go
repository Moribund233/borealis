package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

type ContributionHandler struct {
	svc *service.ContributionService
}

func NewContributionHandler(svc *service.ContributionService) *ContributionHandler {
	return &ContributionHandler{svc: svc}
}

func (h *ContributionHandler) GetCalendar(c *gin.Context) {
	cal, err := h.svc.Get()
	if err != nil {
		handleInternalError(c, err, "failed to get contribution calendar")
		return
	}
	response.OK(c, cal)
}

func (h *ContributionHandler) Refresh(c *gin.Context) {
	cal, err := h.svc.Refresh()
	if err != nil {
		handleInternalError(c, err, "failed to refresh contribution calendar")
		return
	}
	response.OK(c, cal)
}

func (h *ContributionHandler) Status(c *gin.Context) {
	response.OK(c, h.svc.Status())
}
