package app

import (
	"log"
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type TaskService interface {
	Save(t domain.Task) (domain.Task, error)
	FindList(tf database.TasksFilters) ([]domain.Task, error)
	Find(id uint64) (interface{}, error)
	HardDelete(id uint64) error
	Update(t domain.Task) (domain.Task, error)
}

type taskService struct {
	taskRepo database.TaskRepository
}

func NewTaskService(tr database.TaskRepository) TaskService {
	return taskService{
		taskRepo: tr,
	}
}

func (s taskService) Save(t domain.Task) (domain.Task, error) {
	task, err := s.taskRepo.Save(t)
	if err != nil {
		log.Printf("taskService.Save(s.taskRepo.Save): %s", err)
		return domain.Task{}, err
	}
	return task, nil
}

func (s taskService) FindList(tf database.TasksFilters) ([]domain.Task, error) {
	tasks, err := s.taskRepo.FindList(tf)
	if err != nil {
		log.Printf("taskService.FindList(s.taskRepo.FindList): %s", err)
		return nil, err
	}
	return tasks, nil
}

func (s taskService) Find(id uint64) (interface{}, error) {
	task, err := s.taskRepo.Find(id)
	if err != nil {
		log.Printf("taskService.FindList(s.taskRepo.FindList): %s", err)
		return nil, err
	}
	return task, nil
}

func (s taskService) HardDelete(id uint64) error {
	err := s.taskRepo.HardDelete(id)
	if err != nil {
		log.Printf("taskService.HardDelete(s.taskRepo.HardDelete): %s", err)
		return err
	}
	return nil
}

func (s taskService) Update(t domain.Task) (domain.Task, error) {
	t.UpdatedDate = time.Now()

	if t.Deadline != nil && t.Deadline.Before(time.Now()) {
		t.Status = domain.TaskStatusExpired
	}

	updated, err := s.taskRepo.Update(t)
	if err != nil {
		log.Printf("taskService.Update(s.taskRepo.Update): %s", err)
		return domain.Task{}, err
	}

	return updated, nil
}
