package settings

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/url"

	authMiddleware "github.com/Jeff-Rowell/go_htmx/pkg/middleware"
	"github.com/labstack/echo/v4"
)

type IdPFormData struct {
	IdPCertificate string
	IdPSSOURL      string
	IdPEntityId    string
	Error          string
	Success        string
}

type IdP struct {
	IdPCertificate string
	IdPSSOURL      string
	IdPEntityId    string
}

var IDP IdP

func HandleIdpSettings(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleIdpSettings: failed to get username. error: %s", err)
	}
	if c.Request().Header.Get("HX-Request") == "true" {
		return c.Render(http.StatusOK, "settings-idp-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "idp",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
			IdPFormData: IdPFormData{
				IdPCertificate: IDP.IdPCertificate,
				IdPSSOURL:      IDP.IdPSSOURL,
				IdPEntityId:    IDP.IdPEntityId,
			},
		})
	}
	return c.Render(http.StatusOK, "settings-full", Settings{
		IsAdmin:       username == "admin",
		ActiveSection: "idp",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
		IdPFormData: IdPFormData{
			IdPCertificate: IDP.IdPCertificate,
			IdPSSOURL:      IDP.IdPSSOURL,
			IdPEntityId:    IDP.IdPEntityId,
		},
	})
}

func HandleIdPConfiguration(c echo.Context) error {
	username, err := authMiddleware.GetUsername(c)
	if err != nil {
		return fmt.Errorf("HandleIdPConfiguration: failed to get username. error: %s", err)
	}

	idpSSOURL := c.FormValue("idp_sso_url")
	idpEntityId := c.FormValue("idp_entity_id")
	idpCertificate := c.FormValue("idp_certificate")

	_, err = url.Parse(idpSSOURL)
	if err != nil {
		return c.Render(http.StatusBadRequest, "settings-idp-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "idp",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
			IdPFormData: IdPFormData{
				IdPCertificate: idpCertificate,
				IdPSSOURL:      idpSSOURL,
				IdPEntityId:    idpEntityId,
				Error:          "invalid url",
			},
		})
	}

	_, err = url.Parse(idpEntityId)
	if err != nil {
		return c.Render(http.StatusBadRequest, "settings-idp-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "idp",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
			IdPFormData: IdPFormData{
				IdPCertificate: idpCertificate,
				IdPSSOURL:      idpSSOURL,
				IdPEntityId:    idpEntityId,
				Error:          "invalid url",
			},
		})
	}

	block, _ := pem.Decode([]byte(idpCertificate))
	if block == nil || block.Type != "CERTIFICATE" {
		return c.Render(http.StatusBadRequest, "settings-idp-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "idp",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
			IdPFormData: IdPFormData{
				IdPCertificate: idpCertificate,
				IdPSSOURL:      idpSSOURL,
				IdPEntityId:    idpEntityId,
				Error:          "invalid certificate block",
			},
		})
	}

	_, err = x509.ParseCertificate(block.Bytes)
	if err != nil {
		return c.Render(http.StatusBadRequest, "settings-idp-response", Settings{
			IsAdmin:       username == "admin",
			ActiveSection: "idp",
			Username:      username,
			CurrentPage:   CURRENT_PAGE,
			IdPFormData: IdPFormData{
				IdPCertificate: idpCertificate,
				IdPSSOURL:      idpSSOURL,
				IdPEntityId:    idpEntityId,
				Error:          "failed to parse x509 certificate",
			},
		})
	}

	IDP.IdPSSOURL = idpSSOURL
	IDP.IdPEntityId = idpEntityId
	IDP.IdPCertificate = idpCertificate

	return c.Render(http.StatusOK, "settings-idp-response", Settings{
		IsAdmin:       username == "admin",
		ActiveSection: "idp",
		Username:      username,
		CurrentPage:   CURRENT_PAGE,
		IdPFormData: IdPFormData{
			IdPCertificate: IDP.IdPCertificate,
			IdPSSOURL:      IDP.IdPSSOURL,
			IdPEntityId:    IDP.IdPEntityId,
			Success:        "Successfully configured IdP settings",
		},
	})
}
