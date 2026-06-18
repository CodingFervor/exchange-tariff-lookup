package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strconv"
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
	_ = srv.Shutdown(ctx)
}

// corsMiddleware allows cross-origin requests from the separate frontend host.
func corsMiddleware(allowed string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowed)
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
