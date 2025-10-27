package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"go-todo/database"
	"go-todo/models"

	"gorm.io/gorm"
)

type TodoRepository interface {
	GetTodoByID(id uint) (*models.Todo, error)
	GetTodoByName(name string) (*models.Todo, error)
	Create(todo *models.Todo) error
	GetAll(id uint) ([]models.Todo, error)
	GetAllAdmin() ([]models.Todo, error)
	Delete(id uint) error
	Update(id uint, todo *models.Todo) error
}

type todoRepository struct {
	DB    *gorm.DB
	Redis database.RedisClient
}

func NewTodoRepository(db *gorm.DB, redis database.RedisClient) TodoRepository {
	return &todoRepository{
		DB:    db,
		Redis: redis,
	}
}

func (r todoRepository) GetTodoByID(id uint) (*models.Todo, error) {
	// Redis
	ctx := context.Background()
	redisKey := fmt.Sprintf("todo:%d", id)

	val, err := r.Redis.Get(ctx, redisKey)

	if err == nil && val != "" {
		var todo models.Todo
		if err := json.Unmarshal([]byte(val), &todo); err == nil {
			return &todo, nil
		}
	}

	// if data is not cached then fetching db
	var todo models.Todo
	err = r.DB.Where("id = ?", id).First(&todo).Error
	if err != nil {
		return nil, err
	}

	// Cache the result
	todoJSON, _ := json.Marshal(todo)
	r.Redis.Set(ctx, redisKey, todoJSON)

	return &todo, nil
}

func (r todoRepository) GetTodoByName(name string) (*models.Todo, error) {

	ctx := context.Background()
	redisKey := fmt.Sprintf("todo:%s", name)

	val, err := r.Redis.Get(ctx, redisKey)

	// returing redis cached data
	if err == nil && val != "" {
		var todo models.Todo
		if err := json.Unmarshal([]byte(val), &todo); err == nil {
			return &todo, nil
		}
	}
	// if data is not cached then fetching db
	var todo models.Todo
	err = r.DB.Where("name = ?", name).First(&todo).Error
	if err != nil {
		return nil, err
	}

	// Cache the result
	todoJSON, _ := json.Marshal(todo)
	r.Redis.Set(ctx, redisKey, todoJSON)

	return &todo, nil
}

func (r *todoRepository) Create(todo *models.Todo) error {
	err := r.DB.Create(todo).Error

	if err != nil {
		return err
	}

	// Redis
	ctx := context.Background()
	redisKey := fmt.Sprintf("todo:%d", todo.ID)

	// Cache the result
	todoJSON, _ := json.Marshal(todo)
	r.Redis.Set(ctx, redisKey, todoJSON)

	// invalidate all todo
	r.Redis.Del(ctx, "todos:all")

	return nil

}

func (r *todoRepository) GetAllAdmin() ([]models.Todo, error) {

	ctx := context.Background()
	redisKey := "todos:all"

	val, err := r.Redis.Get(ctx, redisKey)

	// returing cached data
	if err == nil && val != "" {
		var todos []models.Todo
		if err := json.Unmarshal([]byte(val), &todos); err == nil {
			return todos, nil
		}
	}

	var todos []models.Todo
	err = r.DB.Find(&todos).Error

	// Cache the result
	todoJSON, _ := json.Marshal(todos)
	r.Redis.Set(ctx, redisKey, todoJSON)

	return todos, err
}

func (r *todoRepository) GetAll(id uint) ([]models.Todo, error) {

	ctx := context.Background()
	redisKey := "todos:all"

	val, err := r.Redis.Get(ctx, redisKey)

	// returing cached data
	if err == nil && val != "" {
		var todos []models.Todo
		if err := json.Unmarshal([]byte(val), &todos); err == nil {
			return todos, nil
		}
	}

	var todos []models.Todo
	err = r.DB.Where("user_id = ?", id).Find(&todos).Error

	// Cache the result
	todoJSON, _ := json.Marshal(todos)
	r.Redis.Set(ctx, redisKey, todoJSON)

	return todos, err
}

func (r *todoRepository) Delete(id uint) error {
	err := r.DB.Where("id = ?", id).Delete(&models.Todo{}).Error

	// Invalidate cache
	ctx := context.Background()
	r.Redis.Del(ctx, fmt.Sprintf("todo:%d", id))
	r.Redis.Del(ctx, "todos:all")
	return err
}

func (r *todoRepository) Update(id uint, todo *models.Todo) error {
	err := r.DB.Model(&models.Todo{}).Where("id = ?", id).Updates(todo).Error

	// Invalidate cache
	ctx := context.Background()
	r.Redis.Del(ctx, fmt.Sprintf("todo:%d", id))
	r.Redis.Del(ctx, "todos:all")

	return err
}
