package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"

	"todo-api/todo"
)

func main() {
	db, err := sql.Open("sqlite3", "./todos.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := todo.NewRepository(db)
	if err := repo.InitDB(); err != nil {
		log.Fatal(err)
	}

	handler := todo.NewHandler(repo)

	r := gin.Default()
	r.Use(todo.MethodMiddleware())

	r.GET("/todos", handler.GetAll)
	r.POST("/todos", handler.Create)
	r.GET("/todos/:id", handler.GetByID)
	r.PUT("/todos/:id", handler.Update)
	r.DELETE("/todos/:id", handler.Delete)

	log.Println("Server running on :8080")
	r.Run(":8080")
}
