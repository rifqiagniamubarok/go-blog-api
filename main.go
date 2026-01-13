package main

import (
	"flag"
	"fmt"
	"go-blog/config"
	"go-blog/config/migrations"
	"go-blog/routes"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Parse command line flags
	seed := flag.Bool("seed", false, "Run database seeder")
	migrate := flag.Bool("migrate", false, "Run database migrations")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	config.ConnectDatabase()

	// If migrate flag is provided, run migrations and exit
	if *migrate {
		fmt.Println("Running database migrations...")
		if err := migrations.RunMigrations(config.DB); err != nil {
			log.Fatal("Migration failed: ", err)
		}
		return
	}

	// If seed flag is provided, run seeder and exit
	if *seed {
		fmt.Println("Running database seeder...")
		config.SeedAdminUser()
		fmt.Println("Seeding completed!")
		return
	}

	r := gin.Default()

	// Configure CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	routes.PostRoutes(r)
	routes.AuthRoutes(r)
	routes.PublicPostRoutes(r)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
