package settings

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type APIKey struct {
	Id          string
	Name        string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	IsRevoked   bool
	IdPFormData IdPFormData
}

type Settings struct {
	APIKeys       []APIKey
	IsAdmin       bool
	ActiveSection string
	Username      string
	CurrentPage   string
	IdPFormData   IdPFormData
}

var ApiKeys = []APIKey{}

func HandleUserSettings(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleSettings: failed to get username. error: %s", err)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "settings-user-response", Settings{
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

type CreateApiKeyModalData struct {
	ApiKeyValue string
	KeyName     string
	ExpiresIn   int
	Error       string
}

func HandleApiKeyModal(c echo.Context) error {
	return c.Render(http.StatusOK, "create-api-key-modal", &CreateApiKeyModalData{})
}

func HandleCreateApiKey(c echo.Context) error {
	expiresIn, err := strconv.Atoi(c.FormValue("expires_in"))
	if err != nil {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "invalid expired_in entry",
		})
	}
	if expiresIn > 365 || expiresIn < 1 {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "api keys must be valid for at least 1 day and rotated every 365 days",
		})
	}

	name := c.FormValue("name")
	if len(name) > 20 {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "api key name cannot exceed 20 characters",
		})
	}
	if len(name) < 1 {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "api key name is required",
		})
	}

	apiKeyId := uuid.NewString()
	expiresDate := time.Now().Add(time.Duration(expiresIn) * time.Hour * 24)
	apiKey := APIKey{
		Id:        apiKeyId,
		Name:      name,
		CreatedAt: time.Now(),
		ExpiresAt: expiresDate,
	}

	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "failed to get username",
		})
	}

	key, err := authMiddleware.CreateAPIToken(username, apiKeyId, expiresDate)
	if err != nil {
		return c.Render(http.StatusBadRequest, "create-api-key-modal", &CreateApiKeyModalData{
			Error: "failed to generate api key",
		})
	}
	ApiKeys = append(ApiKeys, apiKey)
	return c.Render(http.StatusCreated, "api-key-success-modal", &CreateApiKeyModalData{
		ApiKeyValue: *key,
	})
}

func HandleDeleteApiKey(c echo.Context) error {
	apiKeyId := c.Param("id")
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleSettings: failed to get username. error: %s", err)
	}
	found := 0
	for idx, key := range ApiKeys {
		if key.Id == apiKeyId {
			found = idx
			break
		}
	}
	ApiKeys[found].IsRevoked = true
	return c.Render(http.StatusOK, "settings-user-response", Settings{
		APIKeys:       ApiKeys,
		IsAdmin:       username == "admin",
		ActiveSection: "user",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
	})
}
