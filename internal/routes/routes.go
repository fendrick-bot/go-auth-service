package routes

import (
	"net/http"

	"github.com/fendrick-bot/go-auth-service/internal/handlers"
	"github.com/fendrick-bot/go-auth-service/internal/middlewares"
	"github.com/fendrick-bot/go-auth-service/internal/repository"
	"github.com/fendrick-bot/go-auth-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/bun"
)

func AuthRoutes(router *gin.Engine, db *bun.DB, redisClient *redis.Client) {
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(redisClient)

	UserService := services.NewUserService(userRepo)
	RefreshTokenService := services.NewRefreshTokenService(tokenRepo)
	ResetTokenService := services.NewResetTokenService(tokenRepo)
	EmailVerificationService := services.NewEmailVerificationService(tokenRepo)

	authHandler := &handlers.AuthHandler{
		UserService:              UserService,
		RefreshTokenService:      RefreshTokenService,
		ResetTokenService:        ResetTokenService,
		EmailVerificationService: EmailVerificationService,
	}
	// Grouping auth routes
	oauthHandler := &handlers.OAuthHandler{
		UserService:         UserService,
		RefreshTokenService: RefreshTokenService,
	}

	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)

		auth.POST("/login", authHandler.Login)

		auth.GET("/me", middlewares.JWTAuthMiddleware(), authHandler.GetProfile)

		auth.GET("/admin-only",
			middlewares.JWTAuthMiddleware(),
			middlewares.AuthorizeRoles("admin"),
			func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"message": "Welcome, Admin!"}) })

		auth.GET("/user-or-admin", middlewares.JWTAuthMiddleware(), middlewares.AuthorizeRoles("user", "admin"),
			func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{"message": "Hello, user or admin"})
			})

		auth.POST("/refresh-token", authHandler.RefreshToken)

		auth.POST("/request-reset", authHandler.RequestPasswordReset)
		auth.POST("/reset-password", authHandler.ResetPassword)

		auth.POST("/request-email-verification", authHandler.RequestEmailVerification)
		auth.POST("/verify-email", authHandler.VerifyEmail)

		// social logins
		auth.GET("/login/google", oauthHandler.GoogleLogin)
		auth.GET("/callback/google", oauthHandler.GoogleCallback)

		auth.GET("/login/github", oauthHandler.GithubLogin)
		auth.GET("/callback/github", oauthHandler.GithubCallback)
	}

}
