package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/model"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/service"
)

// TariffHandler exposes the tariff / HS-code endpoints.
type TariffHandler struct {
	svc *service.TariffService
}

func NewTariffHandler(svc *service.TariffService) *TariffHandler {
	return &TariffHandler{svc: svc}
}

// Search: GET /tariff/hscodes?q=电子产品
func (h *TariffHandler) Search(c *gin.Context) {
	q := c.Query("q")
	res := h.svc.Search(q)
	c.JSON(http.StatusOK, gin.H{"data": res, "total": len(res)})
}

// Categories: GET /tariff/categories
func (h *TariffHandler) Categories(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"categories": h.svc.Categories()})
}

// Calculate: POST /tariff/calculate
func (h *TariffHandler) Calculate(c *gin.Context) {
	var req model.CalcRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}
	res, err := h.svc.Calculate(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
