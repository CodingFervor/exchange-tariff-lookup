package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/config"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/handler"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/service"
)

func main() {
	cfg := config.Load()
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()
	r.Use(corsMiddleware(cfg.AllowedOrigins))

	rateSvc := service.NewRateService(cfg)
	tariffSvc := service.NewTariffService()
	rateH := handler.NewRateHandler(rateSvc)
	tariffH := handler.NewTariffHandler(tariffSvc)

	r.GET("/health", handler.Health)

	api := r.Group("/api/v1")
	{
		api.GET("/rates/latest", rateH.Latest)
		api.GET("/rates/convert", rateH.Convert)
		api.GET("/rates/currencies", rateH.Currencies)
		api.GET("/rates/history", rateH.History)

		api.GET("/tariff/hscodes", tariffH.Search)
		api.GET("/tariff/categories", tariffH.Categories)
		api.POST("/tariff/calculate", tariffH.Calculate)
	}

	addr := ":" + strconv.Itoa(cfg.Port)
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 10 * time.Second}

	go func() {
		os.Stderr.WriteString("server listening on " + addr + "\n")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			os.Stderr.WriteString("server failed: " + err.Error() + "\n")
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		os.Stderr.WriteString("server shutdown error: " + err.Error() + "\n")
	}
}

// corsMiddleware handles cross-origin requests. `allowed` is either "*" or a
// comma-separated list of origins; a list is matched against the request's
// Origin header so the browser receives exactly one origin (or none).
func corsMiddleware(allowed string) gin.HandlerFunc {
	allowAll := strings.TrimSpace(allowed) == "*" || allowed == ""
	origins := map[string]bool{}
	for _, o := range strings.Split(allowed, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins[o] = true
		}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		switch {
		case allowAll:
			c.Header("Access-Control-Allow-Origin", "*")
		case origin != "" && origins[origin]:
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
