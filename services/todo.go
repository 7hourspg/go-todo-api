package services

import (
	"go-todo/models"
	"go-todo/repositories"
)

type TodoServices struct {
	Repo repositories.TodoRepository
}

func NewTodoServices(repo repositories.TodoRepository) *TodoServices {
	return &TodoServices{
		Repo: repo,
	}
}

func (s TodoServices) GetTodoByID(id uint) (*models.Todo, error) {
	todo, err := s.Repo.GetTodoByID(id)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s TodoServices) GetTodoByName(name string) (*models.Todo, error) {
	todo, err := s.Repo.GetTodoByName(name)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s TodoServices) Create(todo *models.Todo) error {
	err := s.Repo.Create(todo)
	return err
}

func (s TodoServices) GetAll(id uint) ([]models.Todo, error) {
	todos, err := s.Repo.GetAll(id)
	if err != nil {
		return nil, err
	}
	return todos, nil
}

func (s TodoServices) GetAllAdmin() ([]models.Todo, error) {
	todos, err := s.Repo.GetAllAdmin()
	if err != nil {
		return nil, err
	}
	return todos, nil
}

func (s TodoServices) Delete(id uint) error {
	err := s.Repo.Delete(id)
	return err
}

func (s TodoServices) Update(id uint, todo *models.Todo) error {
	err := s.Repo.Update(id, todo)
	return err
}
