package middleware

import "github.com/gofiber/fiber/v2"

func StaticAuth(token string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") != "Bearer "+token {
			return fiber.ErrUnauthorized
		}
		return c.Next()
	}
}
