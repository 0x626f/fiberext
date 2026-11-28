// Package fiberext provides a thin opinionated wrapper around fiber/v3,
// offering builder-style configuration, typed request helpers, and HTTP status
// response helpers.
package fiberext

import "github.com/gofiber/fiber/v3"

// Server is an alias for *fiber.App.
type Server = *fiber.App

// Handler is an alias for fiber.Handler.
type Handler = fiber.Handler

// ErrorHandler is an alias for fiber.ErrorHandler.
type ErrorHandler = fiber.ErrorHandler

// Context is an alias for fiber.Ctx.
type Context = fiber.Ctx
