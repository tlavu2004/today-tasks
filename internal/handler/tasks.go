package handler

import (
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/tlavu2004/today-tasks/internal/model"
	"github.com/tlavu2004/today-tasks/internal/service"
	"net/http"
	"strconv"
)

type errorResponse struct {
	Message string `json:"error"`
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, errorResponse{Message: message})
}

func respond(c *gin.Context, status int, data any, err error) {
	switch {
	case err == nil && status == http.StatusNoContent:
		c.Status(status)
	case err == nil:
		c.JSON(status, data)
	case errors.Is(err, sql.ErrNoRows):
		writeError(c, http.StatusNotFound, "Không tìm thấy công việc.")
	case errors.Is(err, service.ErrInvalid):
		writeError(c, http.StatusBadRequest, err.Error())
	default:
		c.Error(err)
		writeError(c, http.StatusInternalServerError, "Không thể truy cập dữ liệu.")
	}
}

func Register(r *gin.Engine, s service.Tasks) {
	r.GET("/tasks", func(c *gin.Context) {
		tasks, err := s.List()
		respond(c, http.StatusOK, tasks, err)
	})
	r.POST("/tasks", func(c *gin.Context) {
		var input struct {
			Title string `json:"title"`
		}
		if c.ShouldBindJSON(&input) != nil {
			respond(c, http.StatusBadRequest, nil, service.ErrInvalid)
			return
		}
		task, err := s.Create(input.Title)
		respond(c, http.StatusCreated, task, err)
	})
	change := func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			writeError(c, http.StatusBadRequest, "ID không hợp lệ.")
			return
		}
		if c.Request.Method == "DELETE" {
			respond(c, http.StatusNoContent, nil, s.Delete(id))
			return
		}
		var input model.Changes
		if c.ShouldBindJSON(&input) != nil {
			respond(c, http.StatusBadRequest, nil, service.ErrInvalid)
			return
		}
		task, err := s.Update(id, input)
		respond(c, http.StatusOK, task, err)
	}
	r.PATCH("/tasks/:id", change)
	r.DELETE("/tasks/:id", change)
}
