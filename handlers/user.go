package handlers

import (
	"go-todo/models"
	"go-todo/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type userHandlers struct {
	services services.UserServices
}

func NewUserHandlers(h services.UserServices) *userHandlers {
	return &userHandlers{
		services: h,
	}
}

func (u *userHandlers) GetAllAdmin(c *gin.Context) {
	users, err := u.services.GetAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, "Something went wrong")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func (u *userHandlers) GetByID(c *gin.Context) {

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		c.Abort()
		return
	}

	id := userID.(uint)

	user, err := u.services.GetByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Something went wrong")
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

func (u *userHandlers) Create(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindBodyWithJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	if err := u.services.Create(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Woo hoo! user has been created",
	})

}
func (u *userHandlers) Update(c *gin.Context) {

	userID, exists := c.Get("userID")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		c.Abort()
		return
	}

	id := userID.(uint)

	var user models.User

	if err := c.ShouldBindBodyWithJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	if err := u.services.Update(&user, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "User Updated successfully",
	})

}
func (u *userHandlers) Delete(c *gin.Context) {

	userID, exists := c.Get("userID")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not authenticated"})
		c.Abort()
		return
	}

	id := userID.(uint)

	if err := u.services.Delete(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Something went wrong",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "User Deleted successfully",
	})
}
