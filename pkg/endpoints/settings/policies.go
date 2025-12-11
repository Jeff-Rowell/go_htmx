package settings

import (
	"fmt"
	"net/http"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/labstack/echo/v4"
)

func HandlePolicySettings(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandlePolicySettings: failed to get username. error: %s", err)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "settings-policies-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "policies",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
		})
	}
	return c.Render(http.StatusOK, "settings-full", Settings{
		IsAdmin:       username == "admin",
		ActiveSection: "policies",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
	})
}
