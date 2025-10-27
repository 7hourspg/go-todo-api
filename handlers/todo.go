package handlers

import (
	"go-todo/models"
	"go-todo/services"
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	TodoServices *services.TodoServices
}

func NewTodoHandler(h *services.TodoServices) *TodoHandler {
	return &TodoHandler{
		TodoServices: h,
	}
}

func (h TodoHandler) GetTodoByID(c *gin.Context) {

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"Message": "Unable to convet string into integer",
		})
	}

	todo, err := h.TodoServices.GetTodoByID(uint(id))

	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"Message": "Unable to get data",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": todo})

}

func (h TodoHandler) GetTodoByName(c *gin.Context) {

	name := c.Param("name")

	todo, err := h.TodoServices.GetTodoByName(name)

	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"Message": "Unable to get data",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": todo})

}

func (h TodoHandler) GetAllAdmin(c *gin.Context) {
	todos, err := h.TodoServices.GetAllAdmin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": todos})
}

func (h TodoHandler) GetAll(c *gin.Context) {

	// Get user ID from middleware
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		c.Abort()
		return
	}

	todos, err := h.TodoServices.GetAll(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": todos})
}

func (h *TodoHandler) Create(c *gin.Context) {
	var todo models.Todo

	if err := c.ShouldBindBodyWithJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	// Get user ID from middleware
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		c.Abort()
		return
	}

	// Set the user ID for the todo
	todo.UserID = userID.(uint)

	if err := h.TodoServices.Create(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to Create Todo",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Woo hoo! Todo accepted",
	})
}

func (h *TodoHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"Message": "Unable to convet string into integer",
		})
		return
	}

	if err := h.TodoServices.Delete(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to Delete Todo",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo Delted Successfully",
	})
}

func (h *TodoHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)

	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"Message": "Unable to convet string into integer",
		})
		return
	}

	var todo models.Todo

	if err := c.ShouldBindBodyWithJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	if err := h.TodoServices.Update(uint(id), &todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to Delete Todo",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo Updated Successfully",
	})

}
