package settings

import (
	"fmt"
	"net/http"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/labstack/echo/v4"
)

const CURRENT_PAGE = "settings"

func HandleSettings(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleSettings: failed to get username. error: %s", err)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "settings", Settings{
			APIKeys:       ApiKeys,
			IsAdmin:       username == "admin",
			ActiveSection: "user",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
		})
	}
	return c.Render(http.StatusOK, "settings-full", Settings{
		APIKeys:       ApiKeys,
		IsAdmin:       username == "admin",
		ActiveSection: "user",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
	})
}
