package routes

import (
	c "training/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

func IndexRoute(app *fiber.App) {

	api := app.Group("/api")
	{

		middleware := basicAuth(map[string]string{
			"username": "password",
		})
		_ = middleware

		health := api.Group("/health")
		{
			health.Get("/", c.HealthEndpoint)
		}
	}

}

func basicAuth(users map[string]string) fiber.Handler {
	return basicauth.New(basicauth.Config{
		Users: users,
	})
}
