package v1

import (
	"fmt"

	"github.com/badprinter/radagameserver/internal/api/v1/routes"
	"github.com/badprinter/radagameserver/internal/config"
	"github.com/badprinter/radagameserver/internal/storage"
	"github.com/gofiber/fiber/v2"
)

type Server struct {
	app *fiber.App
}

func NewServer() *Server {
	app := fiber.New()
	result := &Server{
		app: app,
	}
	storage.InitDatabaseInstance()
	result.routeRegisters()
	return result
}

func (s *Server) routeRegisters() {
	s.app.Route("/api/v1", func(api fiber.Router) {
		users := api.Group("/users/")
		users.Get("/", routes.UserRead)
		users.Post("/", routes.UserCreate)
		users.Put("/", routes.UserUpdate)
		users.Delete("/", routes.UserDelete)
	})
}

func (s *Server) Start() error {
	return s.app.Listen(
		fmt.Sprint(config.Config.HTTP_HOST, ":", config.Config.HTTP_PORT),
	)
}
