package main

import (
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/Jeff-Rowell/go_htmx/pkg/endpoints"
	"github.com/Jeff-Rowell/go_htmx/pkg/endpoints/auth"
	"github.com/Jeff-Rowell/go_htmx/pkg/endpoints/home"
	"github.com/Jeff-Rowell/go_htmx/pkg/endpoints/settings"
	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	var err error

	funcMap := template.FuncMap{
		"marshal": func(v any) template.JS {
			json, err := json.Marshal(v)
			if err != nil {
				return template.JS("[]")
			}
			return template.JS(json)
		},
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b int) int {
			return a * b
		},
		"min": func(a, b int) int {
			if a < b {
				return a
			}
			return b
		},
		"len": func(v []int) int {
			return len(v)
		},
		"index": func(slice []int, i int) int {
			return slice[i]
		},
		"gt": func(a, b int) bool {
			return a > b
		},
		"lt": func(a, b int) bool {
			return a < b
		},
		"now": func() time.Time {
			return time.Now()
		},
	}
	tmpl := template.New("").Funcs(funcMap)

	tmpl, err = tmpl.ParseGlob("./public/views/pages/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from pages", "error", err)
	}

	tmpl, err = tmpl.ParseGlob("./public/views/pages/auth/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from auth pages", "error", err)
	}

	tmpl, err = tmpl.ParseGlob("./public/views/pages/home/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from home pages", "error", err)
	}

	tmpl, err = tmpl.ParseGlob("./public/views/pages/settings/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from settings pages", "error", err)
	}

	tmpl, err = tmpl.ParseGlob("./public/views/components/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from components pages", "error", err)
	}

	tmpl, err = tmpl.ParseGlob("./public/views/layouts/*.html")
	if err != nil {
		slog.Error("main: failed to parse glob files from layouts", "error", err)
	}

	e := echo.New()
	e.Renderer = endpoints.NewTemplateRenderer(tmpl)
	e.Use(middleware.Logger())

	e.Static("/static", "public/static")
	e.GET("/", func(c echo.Context) error {
		if authMiddleware.IsAuthenticated(c) {
			return c.Redirect(http.StatusFound, "/home")
		}
		return c.Render(http.StatusOK, "login", nil)
	})

	publicGroup := e.Group("/api/v1")
	//publicGroup.GET("/auth/sso", auth.HandleSSOGet) // TODO
	publicGroup.GET("/auth/login", auth.HandleLoginForm)
	publicGroup.POST("/auth/login", auth.HandleLocalLogin)
	publicGroup.POST("/auth/logout", auth.HandleLogout)

	frontendGroup := e.Group("")
	frontendGroup.GET("/home", home.HandleHomePage, authMiddleware.RequireAuth)
	frontendGroup.GET("/tab1", home.HandleTab1, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings", settings.HandleSettings, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings/user", settings.HandleUserSettings, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings/api-key-modal", settings.HandleApiKeyModal, authMiddleware.RequireAuth)
	frontendGroup.POST("/settings/create-api-key", settings.HandleCreateApiKey, authMiddleware.RequireAuth)
	frontendGroup.DELETE("/settings/delete-api-key/:id", settings.HandleDeleteApiKey, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings/idp", settings.HandleIdpSettings, authMiddleware.RequireAuth)
	frontendGroup.POST("/settings/configure-idp", settings.HandleIdPConfiguration, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings/policies", settings.HandlePolicySettings, authMiddleware.RequireAuth)
	frontendGroup.GET("/settings/groups", settings.HandleGroupSettings, authMiddleware.RequireAuth)

	protected := e.Group("/api/v1")
	protected.Use(authMiddleware.RequireAuth)
	protected.GET("/home", home.HandleHomePage)
	protected.GET("/chart1/data", home.HandleChart1Data)
	protected.GET("/chart2/data", home.HandleChart2Data)
	protected.GET("/chart3/data", home.HandleChart3Data)

	protected.GET("/tab1", home.HandleTab1)
	protected.GET("/tab1/download-modal/:id", home.HandleTab1DownloadModal)
	protected.GET("/tab1/update-modal/:id", home.HandleTab1UpdateModal)
	protected.GET("/tab1/delete-modal/:id", home.HandleTab1DeleteModal)
	protected.POST("/tab1/download/:id", home.HandleTab1Download)
	protected.PUT("/tab1/update/:id", home.HandleTab1Update)
	protected.DELETE("/tab1/delete/:id", home.HandleTab1Delete)

	e.Logger.Fatal(e.Start(":80"))
}
