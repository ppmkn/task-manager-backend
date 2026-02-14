package handlers

import "github.com/ppmkn/task-manager-backend/internal/service"

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}
