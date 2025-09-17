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
			"admin": "123456",
		})

		v1 := api.Group("/v1")
		{
			v1.Get("/fact/:num", middleware, c.FactorailEndpoint)
			v1.Post("/register", c.RegisterEndpoint)
		}

		v3 := api.Group("/v3", middleware)
		{
			v3.Get("/tan", c.AsciiEndpoint)
		}

	}

}

func basicAuth(users map[string]string) fiber.Handler {
	return basicauth.New(basicauth.Config{
		Users: users,
	})
}
