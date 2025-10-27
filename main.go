package main

import (
	"fmt"
	"go-todo/database"
	"go-todo/router"
)

func main() {

	// calling DB
	db, err := database.NewDatabase()
	if err != nil {
		fmt.Println("DB is not working properly")
		panic(err)
	}
	defer db.Close()

	r := router.SetUpRouter(db)

	port := "8080"
	fmt.Printf("Server starting on port %s\n", port)
	r.Run(":" + port)
}
