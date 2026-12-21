package routes

import (
	"os"
	c "training/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

func IndexRoute(app *fiber.App) {

	api := app.Group("/api")
	{

		authUser := os.Getenv("BASIC_AUTH_USER")
		authPassword := os.Getenv("BASIC_AUTH_PASS")
		middleware := basicAuth(map[string]string{
			authUser: authPassword,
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
