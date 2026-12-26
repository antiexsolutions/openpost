package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/suite"
)

const suiteSessionCookie = "openpost_session"

// registerSuiteRoutes serves the shared top bar's entries and the sign-out that
// covers every app of the suite. They stay outside the public API contract: only
// the bar and the other apps of the suite call them. A standalone instance
// answers 204 and shows no bar.
func registerSuiteRoutes(e *echo.Echo, settings suite.Settings, tokens *auth.Service, sessionService *sessions.Service) {
	config, err := suite.Parse(settings)
	if err != nil {
		// A mistake here must not keep the app down.
		log.Printf("suite: OPENPOST_SUITE_* is not valid, the shared top bar is off: %v", err)
		config = nil
	}
	e.GET(suite.ConfigPath, func(c echo.Context) error {
		if config == nil {
			return c.NoContent(http.StatusNoContent)
		}
		return c.JSON(http.StatusOK, config)
	})
	if config == nil {
		return
	}
	e.GET(suite.SignoutPath, func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "no-store")
		if !config.Trusted(c.Request().Referer()) {
			return c.Redirect(http.StatusFound, config.SelfURL())
		}
		if cookie, err := c.Cookie(suiteSessionCookie); err == nil {
			if claims, err := tokens.ValidateToken(cookie.Value); err == nil && claims.SessionID != "" {
				if err := sessionService.RevokeSession(c.Request().Context(), claims.UserID, claims.SessionID); err != nil && !errors.Is(err, sql.ErrNoRows) {
					log.Printf("suite: could not revoke the session on sign-out: %v", err)
				}
			}
		}
		c.SetCookie(&http.Cookie{
			Name: suiteSessionCookie, Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: c.Scheme() == "https", SameSite: http.SameSiteLaxMode,
		})
		return c.Redirect(http.StatusFound, config.NextSignout(c.QueryParam("from"), c.QueryParam("state")))
	})
}
