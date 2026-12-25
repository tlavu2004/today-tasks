package main

import (
	"github.com/tlavu2004/today-tasks/internal/handler"
	"github.com/tlavu2004/today-tasks/internal/repository"
	"github.com/tlavu2004/today-tasks/internal/service"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	r.GET("/hello/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{"message": "Hello " + name + "!"})
	})

	store, err := repository.Open(envOrDefault("TASKS_DB_PATH", "today-tasks.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	handler.Register(r, service.Tasks{Tasks: store})
	r.StaticFile("/", "web/index.html")
	r.Static("/web", "web")
	if err := r.Run(envOrDefault("TASKS_ADDR", "127.0.0.1:8080")); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
