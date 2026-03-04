package router

import (
	"github.com/Divyamsirswal/url-shortener/internal/handlers"
	"github.com/Divyamsirswal/url-shortener/internal/middleware"
	"github.com/Divyamsirswal/url-shortener/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(dbPool *pgxpool.Pool) *gin.Engine {
	r := gin.Default()

	userStore := &store.UserStore{DB: dbPool}
	urlStore := &store.URLStore{DB: dbPool}
	authHandler := &handlers.AuthHandler{Store: userStore}
	urlHandler := &handlers.URLHandler{Store: urlStore}

	r.GET("/:short_code", urlHandler.RedirectURL)

	api := r.Group("/api")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
	}

	protected := api.Group("/urls")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/", urlHandler.CreateShortURL)
	}
	return r
}
