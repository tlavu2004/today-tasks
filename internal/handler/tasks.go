package handler

import (
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/tlavu2004/today-tasks/internal/model"
	"github.com/tlavu2004/today-tasks/internal/service"
	"strconv"
)

func respond(c *gin.Context, status int, data any, err error) {
	switch {
	case err == nil:
		c.JSON(status, data)
	case errors.Is(err, sql.ErrNoRows):
		c.JSON(404, gin.H{"error": "Không tìm thấy công việc."})
	case errors.Is(err, service.ErrInvalid):
		c.JSON(400, gin.H{"error": err.Error()})
	default:
		c.Error(err)
		c.JSON(500, gin.H{"error": "Không thể truy cập dữ liệu."})
	}
}

func Register(r *gin.Engine, s service.Tasks) {
	r.GET("/tasks", func(c *gin.Context) {
		tasks, err := s.List()
		respond(c, 200, tasks, err)
	})
	r.POST("/tasks", func(c *gin.Context) {
		var input struct {
			Title string `json:"title"`
		}
		if c.ShouldBindJSON(&input) != nil {
			respond(c, 400, nil, service.ErrInvalid)
			return
		}
		task, err := s.Create(input.Title)
		respond(c, 201, task, err)
	})
	change := func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(400, gin.H{"error": "ID không hợp lệ."})
			return
		}
		if c.Request.Method == "DELETE" {
			respond(c, 204, nil, s.Delete(id))
			return
		}
		var input model.Changes
		if c.ShouldBindJSON(&input) != nil {
			respond(c, 400, nil, service.ErrInvalid)
			return
		}
		task, err := s.Update(id, input)
		respond(c, 200, task, err)
	}
	r.PATCH("/tasks/:id", change)
	r.DELETE("/tasks/:id", change)
}
