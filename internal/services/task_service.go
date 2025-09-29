package services

import (
	"context"
	"fmt"
	"task-manager/internal/db"
	"task-manager/internal/models"
	"task-manager/internal/repos"
)

// TaskService handles business logic
type TaskService struct {
	Repo *repos.TaskRepository
}

// NewTaskService creates a new TaskService
func NewTaskService(repo *repos.TaskRepository) *TaskService {
	return &TaskService{
		Repo: repo,
	}
}

// CreateTask saves task and publishes to Redis
func (s *TaskService) CreateTask(task *models.Task) error {
	err := s.Repo.Create(task)
	if err != nil {
		return err
	}

	ctx := context.Background()
	// publish the task title to Redis channel
	if err := db.RedisClient.Publish(ctx, "tasks_channel", task.Title).Err(); err != nil {
		return err
	}

	// set task in Redis cache
	if err := db.RedisClient.Set(ctx, task.Title, task.Description, 0).Err(); err != nil {
		return err
	}
	return nil
}

// GetTask retrieves a single task (checks cache first)
func (s *TaskService) GetTask(title string) (*models.Task, error) {
	ctx := context.Background()

	cached, err := db.RedisClient.Get(ctx, title).Result()
	if err == nil {
		fmt.Println("Cache hit:", cached)
		return &models.Task{Title: title, Description: cached}, nil
	}

	task, err := s.Repo.FindByTitle(title)
	if err != nil {
		return nil, err
	}

	// update cache
	_ = db.RedisClient.Set(ctx, title, task.Description, 0).Err()
	return task, nil
}

// GetAllTasks retrieves all tasks from repository
func (s *TaskService) GetAllTasks() ([]*models.Task, error) {
	return s.Repo.GetAll()
}

// SubscribeTasks subscribes to Redis channel for demonstration
func (s *TaskService) SubscribeTasks() {
	ctx := context.Background()
	sub := db.RedisClient.Subscribe(ctx, "tasks_channel")
	ch := sub.Channel()

	go func() {
		for msg := range ch {
			fmt.Println("New task published:", msg.Payload)
		}
	}()
}
