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
	e.POST("/users", createUser)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

type User struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email *string   `json:"email"`
}

type CreateUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func createUser(c *echo.Context) error {
	//Throw error if content type isn't application/json
	contentType := c.Request().Header.Get("Content-Type")
	if contentType != "application/json" {
		return echo.NewHTTPError(http.StatusUnsupportedMediaType, "Content-Type not supported")
	}

	var dto CreateUser
	if err := c.Bind(&dto); err != nil {
		return echo.ErrBadRequest
	}

	return c.JSON(http.StatusCreated, User{
		ID:    uuid.New(),
		Name:  dto.Name,
		Email: &dto.Email,
	})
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
