// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: © 2015 LabStack LLC and Echo contributors

package middleware

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// AutoHeadConfig defines the config for AutoHead middleware.
type AutoHeadConfig struct {
	// Skipper defines a function to skip middleware.
	Skipper Skipper
}

// DefaultAutoHeadConfig is the default AutoHead middleware config.
var DefaultAutoHeadConfig = AutoHeadConfig{
	Skipper: DefaultSkipper,
}

// AutoHead returns an AutoHead middleware that automatically handles HEAD requests
// for routes that only have a GET handler registered. It executes the full
// GET handler chain (producing correct headers and status code) while
// suppressing the response body.
//
// If an explicit HEAD route is registered for the path, the middleware does
// not interfere and the explicit handler is used.
//
// This middleware must be registered with Use (post-routing):
//
//	e.Use(middleware.AutoHead())
func AutoHead() echo.MiddlewareFunc {
	return AutoHeadWithConfig(DefaultAutoHeadConfig)
}

// AutoHeadWithConfig returns an AutoHead middleware with config or panics on invalid configuration.
func AutoHeadWithConfig(config AutoHeadConfig) echo.MiddlewareFunc {
	return toMiddlewareOrPanic(config)
}

// ToMiddleware converts AutoHeadConfig to middleware or returns an error for invalid configuration.
func (config AutoHeadConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	if config.Skipper == nil {
		config.Skipper = DefaultAutoHeadConfig.Skipper
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if config.Skipper(c) {
				return next(c)
			}

			req := c.Request()
			if req.Method != http.MethodHead {
				return next(c)
			}

			// After routing, check if the router found a matching HEAD handler.
			// RouteInfo().Name is MethodNotAllowedRouteName when no HEAD route
			// exists but another method matched the path
			if c.RouteInfo().Name != echo.MethodNotAllowedRouteName {
				return next(c)
			}

			// No HEAD route. Re-route the request as GET
			req.Method = http.MethodGet
			handler := c.Echo().Router().Route(c)

			// If re-routing as GET did not find a handler either, restore
			// the original method and fall through to the default MethodNotAllowed handler
			if c.RouteInfo().Name == echo.MethodNotAllowedRouteName {
				req.Method = http.MethodHead
				return next(c)
			}

			// Wrap the response writer to suppress the body
			originalWriter := c.Response()
			c.SetResponse(&headResponseWriter{ResponseWriter: originalWriter})

			// Restore method to HEAD so handlers/middleware see the true method
			req.Method = http.MethodHead

			return handler(c)
		}
	}, nil
}

// headResponseWriter wraps http.ResponseWriter and discards all body writes
// while preserving headers and status code.
type headResponseWriter struct {
	http.ResponseWriter
}

func (w *headResponseWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

func (w *headResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
