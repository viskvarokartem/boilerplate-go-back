package controllers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type TaskController struct {
	taskService app.TaskService
}

func NewTaskController(ts app.TaskService) TaskController {
	return TaskController{
		taskService: ts,
	}
}

func (c TaskController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController.Save(requests.Bind): %s", err)
			BadRequest(w, err)
			return
		}

		task.UserID = user.Id
		task.Status = domain.NewTaskStatus
		task, err = c.taskService.Save(task)
		if err != nil {
			log.Printf("TaskController.Save(c.taskService.Save): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}
}

func (c TaskController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != task.UserID {
			err := errors.New("access denied")
			Forbidden(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}
}

func (c TaskController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		status := ""
		if r.URL.Query().Has("status") {
			status = r.URL.Query().Get("status")
		}

		search := ""
		if r.URL.Query().Has("search") {
			search = r.URL.Query().Get("search")
		}

		filters := database.TasksFilters{
			UserId: user.Id,
			Status: status,
			Search: search,
		}

		tasks, err := c.taskService.FindList(filters)
		if err != nil {
			log.Printf("TaskController.FindList(c.taskService.FindList): %s", err)
			InternalServerError(w, err)
			return
		}

		tasksDto := resources.TasksDto{}
		tasksDto = tasksDto.DomainToDto(tasks)
		Success(w, tasksDto)
	}
}

func (c TaskController) HardDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != task.UserID {
			err := errors.New("access denied")
			Forbidden(w, err)
			return
		}

		err := c.taskService.HardDelete(task.Id)
		if err != nil {
			log.Printf("TaskController.Delete(c.taskService.Delete): %s", err)
			InternalServerError(w, err)
			return
		}

		Success(w, map[string]string{"message": "Task deleted successfully"})
	}
}

func (c TaskController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if task.UserID != user.Id {
			Forbidden(w, errors.New("access denied"))
			return
		}

		updatedTask, err := requests.Bind[requests.TaskUpdateRequest, domain.Task](
			r,
			requests.TaskUpdateRequest{},
			domain.Task{},
		)
		if err != nil {
			BadRequest(w, err)
			return
		}

		if updatedTask.Title != "" {
			task.Title = updatedTask.Title
		}
		if updatedTask.Description != nil {
			task.Description = updatedTask.Description
		}
		if updatedTask.Deadline != nil {
			task.Deadline = updatedTask.Deadline
		}
		if updatedTask.Status != "" {
			task.Status = updatedTask.Status
		} else {
			task.Status = domain.InProgressTaskStatus
		}

		task.UpdatedDate = time.Now()

		task, err = c.taskService.Update(task)
		if err != nil {
			InternalServerError(w, err)
			return
		}

		dto := resources.TaskDto{}.DomainToDto(task)
		Success(w, dto)
	}
}
