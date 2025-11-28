package main

import (
	"abcen-api/hooks"
	"abcen-api/middleware"
	"abcen-api/routes/generated"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: Failed to load the .env file. Make sure the file exists or that the environment variables are set manually.")
	}
	appController, err := InitializeApp()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}

	hooks.RegisterAppHooks(appController.HookManager)

	app := gin.Default()

	v1 := app.Group("/api/v1")
	v1.Use(middleware.JWTAuthMiddleware())
	{

		generated.RegisterImportLogRoutes(v1, appController.ImportLogController)
		generated.RegisterCorporateRoutes(v1, appController.CorporateController)
		generated.RegisterDepartmentRoutes(v1, appController.DepartmentController)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(app.Run(":" + port))
}
