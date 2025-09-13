package main

import (
	"healthcare/internal/config"
	"healthcare/internal/handler"
	"healthcare/internal/repository"
	"healthcare/internal/service"
	"healthcare/pkg/middleware"
	"healthcare/pkg/routers"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	dsn := os.Getenv("DSN")
	
	db, err := config.ConnectDB(dsn)
	if err != nil {
		log.Fatalf("fail to connect database: %v", err)
	}
	defer db.Close()

	secret := os.Getenv("SECRET_KEY")
	
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, secret)
	authHandler := handler.NewAuthHandler(authService)
	tokenManager := service.NewTokenManager(secret)

	shiftRepo := repository.NewShiftRepository(db)
	shiftService := service.NewShiftService(shiftRepo)
	shiftHandler := handler.NewShiftHandler(shiftService)

	leaveRequestRepo := repository.NewLeaveRequestRepository(db)
	leaveRequestService := service.NewLeaveRequestService(leaveRequestRepo)
	leaveRequestHandler := handler.NewLeaveRequestHandler(leaveRequestService)

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTION",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	auth := app.Group("/auth")
	routers.AuthRoutes(auth, authHandler)

	shift := app.Group("/shift", middleware.AuthorizeUser(tokenManager))
	routers.ShiftRoutes(shift, shiftHandler)

	leave := app.Group("/leave-requests", middleware.AuthorizeUser(tokenManager))
	routers.LeaveRoutes(leave, leaveRequestHandler)

	app.Get("/hello", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Listen(":8080")
}