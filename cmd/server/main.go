package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/yourname/task-suite/internal/database"
	"github.com/yourname/task-suite/internal/handlers"
)

func main() {
	_ = godotenv.Load()

	db, err := database.ConnectAndMigrate()
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	// ✅ CORS: allow file:// (Origin:null) and all localhost origins
	cfg := cors.Config{
		AllowOrigins: []string{"*"}, // fine for local/demo; tighten for prod
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
		MaxAge: 12 * time.Hour,
		// file:// pages send Origin: null — allow those too:
		AllowOriginFunc: func(origin string) bool {
			// accept empty or "null" origins (e.g., file://)
			return origin == "" || origin == "null"
		},
	}
	r.Use(cors.New(cfg))

	// ✅ Global OPTIONS handler so preflight never 404s
	r.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204)
	})

	api := r.Group("/api/v1")
	{
		h := handlers.NewTaskHandler(db)
		api.POST("/tasks", h.CreateTask)
		api.GET("/tasks", h.ListTasks)
		api.GET("/tasks/:id", h.GetTask)
		api.PUT("/tasks/:id", h.UpdateTask)
		api.DELETE("/tasks/:id", h.DeleteTask)
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
