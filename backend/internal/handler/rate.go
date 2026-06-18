package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/model"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/service"
)

// RateHandler exposes the exchange-rate endpoints.
type RateHandler struct {
	svc *service.RateService
}

func NewRateHandler(svc *service.RateService) *RateHandler {
	return &RateHandler{svc: svc}
}

// Latest: GET /rates/latest?base=USD&symbols=CNY,EUR
func (h *RateHandler) Latest(c *gin.Context) {
	base := c.DefaultQuery("base", "USD")
	symbols := c.Query("symbols")
	r, err := h.svc.Latest(base, symbols)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

// Convert: GET /rates/convert?from=USD&to=CNY&amount=100
func (h *RateHandler) Convert(c *gin.Context) {
	from := c.DefaultQuery("from", "USD")
	to := c.DefaultQuery("to", "CNY")
	amount, err := strconv.ParseFloat(c.DefaultQuery("amount", "1"), 64)
	if err != nil || amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "amount must be a positive number"})
		return
	}
	r, err := h.svc.Convert(from, to, amount)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

// Currencies: GET /rates/currencies
func (h *RateHandler) Currencies(c *gin.Context) {
	cur, err := h.svc.Currencies()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"currencies": cur})
}

// History: GET /rates/history?base=USD&symbols=CNY&start=2026-05-01&end=2026-06-01
func (h *RateHandler) History(c *gin.Context) {
	base := c.DefaultQuery("base", "USD")
	symbols := c.Query("symbols")
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end dates are required (YYYY-MM-DD)"})
		return
	}
	r, err := h.svc.History(base, symbols, start, end)
	if err != nil {
		c.JSON(statusFor(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

// Health: GET /health
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, model.HealthResponse{Status: "ok", Time: time.Now()})
}

// statusFor picks an HTTP status from a service error. Errors that describe
// bad client input (invalid currency, bad amount, malformed date, unknown
// hscode) are 400; only genuine upstream-transport failures stay 502.
func statusFor(err error) int {
	msg := err.Error()
	if strings.Contains(msg, "upstream") || strings.Contains(msg, "fetch ") {
		return http.StatusBadGateway
	}
	return http.StatusBadRequest
}
