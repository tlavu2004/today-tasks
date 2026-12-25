package main

import (
	"github.com/tlavu2004/today-tasks/internal/handler"
	"github.com/tlavu2004/today-tasks/internal/repository"
	"github.com/tlavu2004/today-tasks/internal/service"
	"log"
	"net/http"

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

	store, err := repository.Open("today-tasks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	handler.Register(r, service.Tasks{Tasks: store})
	r.StaticFile("/", "web/index.html")
	r.Static("/web", "web")
	r.Static("/docs", "docs")
	if err := r.Run("127.0.0.1:8080"); err != nil {
		log.Print(err)
	}
}
