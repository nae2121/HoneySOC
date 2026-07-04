package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"minisoc/backend/internal/alerts"
	"minisoc/backend/internal/dashboard"
	"minisoc/backend/internal/db"
	"minisoc/backend/internal/detection"
	"minisoc/backend/internal/events"
)

func main() {
	databaseURL := getenv("DATABASE_URL", "postgres://minisoc:minisoc@localhost:5432/minisoc?sslmode=disable")
	port := getenv("PORT", "8080")

	conn, err := db.Connect(databaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer conn.Close()

	if err := db.RunMigrations(conn, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	eventRepo := events.NewRepository(conn)
	alertRepo := alerts.NewRepository(conn)
	engine := detection.NewEngine(eventRepo, alertRepo)

	eventService := events.NewService(eventRepo, engine)
	alertService := alerts.NewService(alertRepo)
	dashboardService := dashboard.NewService(conn)

	router := gin.Default()
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatalf("set trusted proxies: %v", err)
	}
	router.Use(corsMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api")
	events.RegisterRoutes(api, events.NewHandler(eventService))
	alerts.RegisterRoutes(api, alerts.NewHandler(alertService))
	dashboard.RegisterRoutes(api, dashboard.NewHandler(dashboardService))
	api.GET("/rules", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"rules": detection.RuleCatalog()})
	})

	log.Printf("Mini SOC API listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("start server: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	config := cors.DefaultConfig()
	origins := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN"))
	if origins == "" || origins == "*" {
		config.AllowAllOrigins = true
	} else {
		config.AllowOrigins = splitCSV(origins)
	}
	config.AllowMethods = []string{"GET", "POST", "PATCH", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	return cors.New(config)
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
