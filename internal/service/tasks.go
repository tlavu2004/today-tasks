package service

import (
	"errors"
	"github.com/tlavu2004/today-tasks/internal/model"
	"github.com/tlavu2004/today-tasks/internal/repository"
	"strings"
	"unicode/utf8"
)

type Tasks struct{ *repository.Tasks }

var ErrInvalid = errors.New("Dữ liệu không hợp lệ. Tên công việc cần từ 1 đến 200 ký tự.")

func valid(title string) bool { return title != "" && utf8.RuneCountInString(title) <= 200 }

func (s Tasks) Create(title string) (model.Task, error) {
	title = strings.TrimSpace(title)
	if !valid(title) {
		return model.Task{}, ErrInvalid
	}
	return s.Tasks.Create(title)
}

func (s Tasks) Update(id int64, c model.Changes) (model.Task, error) {
	if c.Title != nil {
		*c.Title = strings.TrimSpace(*c.Title)
		if !valid(*c.Title) {
			return model.Task{}, ErrInvalid
		}
	} else if c.Completed == nil {
		return model.Task{}, ErrInvalid
	}
	return s.Tasks.Update(id, c)
}
