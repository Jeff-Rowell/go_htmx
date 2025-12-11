package auth

import (
	"fmt"
	"net/http"
	"os"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/labstack/echo/v4"
)

type FormData struct {
	Username string
	Password string
}

type LoginResponse struct {
	FormData FormData
	Error    string
}

func HandleLocalLogin(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	formData := FormData{
		Username: username,
		Password: password,
	}

	if username == "" {
		response := &LoginResponse{
			FormData: formData,
			Error:    "username is required",
		}
		return c.Render(http.StatusUnprocessableEntity, "login-form", response)
	}

	if password == "" {
		response := &LoginResponse{
			FormData: formData,
			Error:    "password is required",
		}
		return c.Render(http.StatusUnprocessableEntity, "login-form", response)
	}
	fmt.Println(os.Getenv("USERNAME"))
	fmt.Println(os.Getenv("PASSWORD"))

	if username != os.Getenv("USERNAME2") || password != os.Getenv("PASSWORD") {
		response := &LoginResponse{
			FormData: formData,
			Error:    "invalid username or password",
		}
		return c.Render(http.StatusUnauthorized, "login-form", response)
	}

	authMiddleware.SetUserToken(c, username)
	c.Response().Header().Set("HX-Redirect", "/home")
	return c.Render(http.StatusOK, "authenticated", nil)
}

func HandleLoginForm(c echo.Context) error {
	return c.Render(http.StatusOK, "login-form", nil)
}

func HandleSSOGet(c echo.Context) error {
	return c.Render(http.StatusOK, "sso", nil)
}

func HandleLogout(c echo.Context) error {
	authMiddleware.ClearUserToken(c)
	c.Response().Header().Set("HX-Refresh", "true")
	c.Response().Header().Set("HX-Redirect", "/")
	return c.NoContent(http.StatusOK)
}
