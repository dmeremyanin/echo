// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: © 2015 LabStack LLC and Echo contributors

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestAutoHead(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/users", func(c *echo.Context) error {
		c.Response().Header().Set("X-Custom", "value")
		return c.String(http.StatusOK, "users list")
	})

	req := httptest.NewRequest(http.MethodHead, "/users", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "value", rec.Header().Get("X-Custom"))
	assert.Empty(t, rec.Body.String())
}

func TestAutoHead_nonHeadRequest(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/test", func(c *echo.Context) error {
		return c.String(http.StatusOK, "hello")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "hello", rec.Body.String())
}

func TestAutoHead_preservesContentType(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/data", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"key": "val"})
	})

	req := httptest.NewRequest(http.MethodHead, "/data", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get(echo.HeaderContentType), echo.MIMEApplicationJSON)
	assert.Empty(t, rec.Body.String())
}

func TestAutoHead_explicitHeadRoute(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/info", func(c *echo.Context) error {
		c.Response().Header().Set("X-Source", "get")
		return c.String(http.StatusOK, "get response")
	})
	e.HEAD("/info", func(c *echo.Context) error {
		c.Response().Header().Set("X-Source", "head")
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodHead, "/info", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	// Explicit HEAD handler should win
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "head", rec.Header().Get("X-Source"))
	assert.Empty(t, rec.Body.String())
}

func TestAutoHead_skipper(t *testing.T) {
	e := echo.New()
	m, err := AutoHeadConfig{
		Skipper: func(c *echo.Context) bool { return true },
	}.ToMiddleware()
	assert.NoError(t, err)
	e.Use(m)
	e.GET("/skip", func(c *echo.Context) error {
		return c.String(http.StatusOK, "body")
	})

	req := httptest.NewRequest(http.MethodHead, "/skip", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	// Middleware skipped — HEAD to a GET-only route returns 405
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

func TestAutoHead_withRouteMiddleware(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	routeMW := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Response().Header().Set("X-Via-Middleware", "true")
			return next(c)
		}
	}
	e.GET("/mw", func(c *echo.Context) error {
		c.Response().Header().Set("X-Handler", "true")
		return c.String(http.StatusOK, "with middleware")
	}, routeMW)

	req := httptest.NewRequest(http.MethodHead, "/mw", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "true", rec.Header().Get("X-Handler"))
	assert.Empty(t, rec.Body.String())
}

func TestAutoHead_noMatchingRoute(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/exists", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodHead, "/not-exists", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	// No GET route for this path either — should be 404
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAutoHead_postOnlyRoute(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.POST("/submit", func(c *echo.Context) error {
		return c.String(http.StatusOK, "submitted")
	})

	req := httptest.NewRequest(http.MethodHead, "/submit", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	// POST-only route — HEAD should not be auto-handled, returns 405
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}

func TestAutoHead_paramRoute(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/users/:id", func(c *echo.Context) error {
		c.Response().Header().Set("X-User", c.Param("id"))
		return c.String(http.StatusOK, "user "+c.Param("id"))
	})

	req := httptest.NewRequest(http.MethodHead, "/users/42", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "42", rec.Header().Get("X-User"))
	assert.Empty(t, rec.Body.String())
}

func TestAutoHead_methodRestored(t *testing.T) {
	e := echo.New()
	e.Use(AutoHead())
	var capturedMethod string
	e.GET("/check", func(c *echo.Context) error {
		capturedMethod = c.Request().Method
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodHead, "/check", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, http.MethodHead, capturedMethod)
}

func BenchmarkAutoHead(b *testing.B) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodHead, "/", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
	}
}

func BenchmarkAutoHead_passthrough(b *testing.B) {
	e := echo.New()
	e.Use(AutoHead())
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
	}
}
