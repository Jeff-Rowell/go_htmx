package settings

import (
	"fmt"
	"net/http"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/labstack/echo/v4"
)

func HandleGroupSettings(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleGroupSettings: failed to get username. error: %s", err)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "settings-groups-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "groups",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
		})
	}
	return c.Render(http.StatusOK, "settings-full", Settings{
		IsAdmin:       username == "admin",
		ActiveSection: "groups",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
	})
}
