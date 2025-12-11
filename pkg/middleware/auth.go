package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"gopkg.in/ini.v1"
)

const (
	jwtCookieName = "auth_token"
	jwtExpiration = 24 * time.Hour
)

type Claims struct {
	Username string  `json:"username"`
	IsAdmin  bool    `json:"is_admin"`
	TokenId  *string `json:"tokenId"`
	jwt.RegisteredClaims
}

func JWTConfig() echojwt.Config {
	cfg, err := ini.Load("/etc/resources/jwt.ini")
	if err != nil {
		log.Fatalf("NewAuthMiddleware: failed to read jwt.ini file. error: %s", err)
	}

	return echojwt.Config{
		SigningKey:  []byte(cfg.Section("jwt").Key("secret").String()),
		TokenLookup: "cookie:auth_token,header:Authorization:Bearer ",
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(Claims)
		},
		ErrorHandler: func(c echo.Context, err error) error {
			return handleUnauthorized(c)
		},
		SuccessHandler: func(c echo.Context) {
			user := c.Get("user").(*jwt.Token)
			claims := user.Claims.(*Claims)
			c.Set("username", claims.Username)
			c.Set("is_admin", claims.IsAdmin)
			c.Set("claims", claims)
		},
	}
}

var RequireAuth = echojwt.WithConfig(JWTConfig())

func RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		isAdmin, ok := c.Get("is_admin").(bool)
		if !ok || !isAdmin {
			if isJSONRequest(c) {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "admin access required",
				})
			}
			if c.Request().Header.Get("HX-Request") == "true" {
				c.Response().Header().Set("HX-Redirect", "/")
				return c.NoContent(http.StatusForbidden)
			}
			return c.Redirect(http.StatusSeeOther, "/")
		}
		return next(c)
	}
}

func CreateAPIToken(username string, tokenId string, expiresAt time.Time) (*string, error) {
	claims := &Claims{
		Username: username,
		IsAdmin:  username == "admin",
		TokenId:  &tokenId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "hpotter",
		},
	}

	cfg, err := ini.Load("/etc/resources/jwt.ini")
	if err != nil {
		log.Fatalf("NewAuthMiddleware: failed to read jwt.ini file. error: %s", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	tokenString, err := token.SignedString([]byte(cfg.Section("jwt").Key("secret").String()))
	if err != nil {
		return nil, fmt.Errorf("SetUserToken: failed to sign token. error: %s", err)
	}
	return &tokenString, nil
}

func SetUserToken(c echo.Context, username string) error {
	claims := &Claims{
		Username: username,
		IsAdmin:  username == "admin",
		TokenId:  nil,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtExpiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "hpotter",
		},
	}

	cfg, err := ini.Load("/etc/resources/jwt.ini")
	if err != nil {
		log.Fatalf("NewAuthMiddleware: failed to read jwt.ini file. error: %s", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.Section("jwt").Key("secret").String()))
	if err != nil {
		return fmt.Errorf("SetUserToken: failed to sign token. error: %s", err)
	}

	cookie := &http.Cookie{
		Name:     jwtCookieName,
		Value:    tokenString,
		Path:     "/",
		MaxAge:   int(jwtExpiration.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	c.SetCookie(cookie)

	return nil
}

func ClearUserToken(c echo.Context) error {
	cookie := &http.Cookie{
		Name:     jwtCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	c.SetCookie(cookie)
	return nil
}

func GetUsername(c echo.Context) (string, error) {
	username, ok := c.Get("username").(string)
	if !ok || username == "" {
		return "", fmt.Errorf("GetUsername: username not found in context")
	}
	return username, nil
}

func GetUserID(c echo.Context) (string, error) {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return "", fmt.Errorf("GetUserID: user_id not found in context")
	}
	return userID, nil
}

func GetClaims(c echo.Context) (*Claims, error) {
	claims, ok := c.Get("claims").(*Claims)
	if !ok {
		return nil, fmt.Errorf("GetClaims: claims not found in context")
	}
	return claims, nil
}

func IsAuthenticated(c echo.Context) bool {
	cookie, err := c.Cookie(jwtCookieName)
	if err == nil && cookie.Value != "" {
		return validateToken(cookie.Value) == nil
	}

	authHeader := c.Request().Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			return validateToken(parts[1]) == nil
		}
	}

	return false
}

func IsAdmin(c echo.Context) bool {
	isAdmin, ok := c.Get("is_admin").(bool)
	return ok && isAdmin
}

func validateToken(tokenString string) error {
	cfg, err := ini.Load("/etc/resources/jwt.ini")
	if err != nil {
		log.Fatalf("NewAuthMiddleware: failed to read jwt.ini file. error: %s", err)
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.Section("jwt").Key("secret").String()), nil
	})

	if err != nil {
		return err
	}

	// todo: read tokens from db and check the if the token id is revoked
	claims := token.Claims.(*Claims)
	if claims.TokenId != nil {
		return validateAPIToken(*claims.TokenId)
	}

	if !token.Valid {
		return fmt.Errorf("invalid token")
	}

	return nil
}

func validateAPIToken(tokenId string) error {
	if tokenId == "" {
		return nil
	}
	return nil
}

func handleUnauthorized(c echo.Context) error {
	if isJSONRequest(c) {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
	}

	if c.Request().Header.Get("HX-Request") == "true" {
		c.Response().Header().Set("HX-Redirect", "/")
		return c.NoContent(http.StatusUnauthorized)
	}

	return c.Redirect(http.StatusSeeOther, "/")
}

func isJSONRequest(c echo.Context) bool {
	accept := c.Request().Header.Get("Accept")
	contentType := c.Request().Header.Get("Content-Type")
	return strings.Contains(accept, "application/json") ||
		strings.Contains(contentType, "application/json") ||
		strings.HasPrefix(c.Path(), "/api/")
}
