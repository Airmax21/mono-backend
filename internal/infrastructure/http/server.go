package http

import (
	"mono-backend/config"
	"net/http"
	"time"

	_ "mono-backend/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	authMiddleware "mono-backend/internal/infrastructure/http/middleware"
)

type ServerConfig struct {
	Port      string
	Container *AppContainer
}

func NewHttpServer(cfg ServerConfig) *http.Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Serve static upload files
	router.Static("/uploads", "./uploads")

	// Swagger documentation route
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	apiV1 := router.Group("/api/v1")
	{
		apiV1.GET("/health", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"status":     "healthy",
				"engine":     "Gin",
				"timestamp":  time.Now().Format(time.RFC3339),
				"version":    config.Version,
				"commit":     config.Commit,
				"build_time": config.BuildTime,
			})
		})

		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", cfg.Container.AuthController.Register)
			authGroup.POST("/login", cfg.Container.AuthController.Login)
			authGroup.POST("/refresh", cfg.Container.AuthController.Refresh)
			authGroup.POST("/profile-photo", authMiddleware.AuthMiddleware(), cfg.Container.AuthController.UploadProfilePhoto)
			authGroup.GET("/profile", authMiddleware.AuthMiddleware(), cfg.Container.AuthController.GetProfile)
		}

		walletGroup := apiV1.Group("/wallets", authMiddleware.AuthMiddleware())
		{
			walletGroup.POST("", cfg.Container.WalletController.Create)
			walletGroup.GET("", cfg.Container.WalletController.GetList)
			walletGroup.GET("/:id", cfg.Container.WalletController.GetByID)
			walletGroup.PUT("/:id", cfg.Container.WalletController.Update)
			walletGroup.DELETE("/:id", cfg.Container.WalletController.Delete)
		}

		llmGroup := apiV1.Group("/llm", authMiddleware.AuthMiddleware())
		{
			llmGroup.POST("/chat", cfg.Container.LLMController.ChatStream)
			llmGroup.POST("/analyze", cfg.Container.LLMController.AnalyzeFinance)
			llmGroup.GET("/config", cfg.Container.LLMController.GetConfig)
			llmGroup.PUT("/config", cfg.Container.LLMController.UpdateConfig)
			llmGroup.GET("/sessions", cfg.Container.LLMController.GetSessions)
			llmGroup.POST("/sessions", cfg.Container.LLMController.CreateSession)
			llmGroup.GET("/sessions/:id/messages", cfg.Container.LLMController.GetMessages)
			llmGroup.DELETE("/sessions/:id", cfg.Container.LLMController.DeleteSession)
		}

		txGroup := apiV1.Group("/transactions", authMiddleware.AuthMiddleware())
		{
			txGroup.POST("/manual", cfg.Container.TxController.CreateManual)
			txGroup.POST("/estatement/upload", cfg.Container.TxController.UploadEStatement)
			txGroup.GET("", cfg.Container.TxController.GetList)
			txGroup.PUT("/:id", cfg.Container.TxController.Update)
			txGroup.GET("/summary", cfg.Container.TxController.GetSummary)
			txGroup.GET("/statistics", cfg.Container.TxController.GetStatistics)
		}

		budgetGroup := apiV1.Group("/budgets", authMiddleware.AuthMiddleware())
		{
			budgetGroup.POST("", cfg.Container.BudgetController.Create)
			budgetGroup.GET("", cfg.Container.BudgetController.GetList)
			budgetGroup.GET("/:id", cfg.Container.BudgetController.GetByID)
			budgetGroup.PUT("/:id", cfg.Container.BudgetController.Update)
			budgetGroup.DELETE("/:id", cfg.Container.BudgetController.Delete)
		}
	}

	return &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}
