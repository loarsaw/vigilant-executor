package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"vigilant-executor/internal/config"
	"vigilant-executor/internal/storage"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf(" Failed to load configuration: %v", err)
	}
	log.Printf("Configuration loaded (Port: %s)", cfg.ServerPort)

	database, err := storage.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	if err := storage.RunMigrations(database); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "vigilant-executor",
		})
	})

	r.GET("/api/v1/languages", func(c *gin.Context) {
		rows, err := database.Query("SELECT id, name, display_name, version FROM languages WHERE is_enabled = true")
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to fetch languages"})
			return
		}
		defer rows.Close()

		var languages []gin.H
		for rows.Next() {
			var id int
			var name, displayName, version string
			rows.Scan(&id, &name, &displayName, &version)
			languages = append(languages, gin.H{
				"id":           id,
				"name":         name,
				"display_name": displayName,
				"version":      version,
			})
		}
		c.JSON(200, languages)
	})

	addr := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("Server listening on %s", addr)
	log.Println("Endpoints:")
	log.Println("   GET  /health")
	log.Println("   GET  /api/v1/languages")

	go func() {
		if err := r.Run(addr); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
