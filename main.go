package main

import (
	"net/http"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Hello world!",
		})
	})

	e.GET("/users", getUsers)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

type User struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func getUsers(c *echo.Context) error {
	users := make([]User, 0)
	users = append(append(append(users, User{

		ID:   uuid.NewV7(),
		Name: "John Doe",
	}), User{
		ID:   uuid.NewV7(),
		Name: "Jane Doe",
	}), User{
		ID:   uuid.NewV7(),
		Name: "Johnson Doe",
	})
	return c.JSON(http.StatusOK, users)

}
