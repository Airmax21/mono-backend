package http

import (
	"mono-backend/config"
	"mono-backend/internal/app/command/auth"
	budgetCmd "mono-backend/internal/app/command/budgets"
	txCmd "mono-backend/internal/app/command/transactions"
	"mono-backend/internal/app/command/wallets"
	budgetQuery "mono-backend/internal/app/query/budgets"
	llmQuery "mono-backend/internal/app/query/llm"
	txQuery "mono-backend/internal/app/query/transactions"
	walletQuery "mono-backend/internal/app/query/wallets"
	"mono-backend/internal/infrastructure/http/controller"
	infraLLM "mono-backend/internal/infrastructure/llm"
	"mono-backend/internal/infrastructure/repository"

	"gorm.io/gorm"
)

type AppContainer struct {
	TxController     *controller.TransactionController
	AuthController   *controller.AuthController
	WalletController *controller.WalletController
	LLMController    *controller.LLMController
	BudgetController *controller.BudgetController
}

func NewAppContainer(db *gorm.DB) *AppContainer {
	cfg := config.LoadConfig()

	// Services
	llmService := infraLLM.NewOllamaLLMService(cfg.OllamaURL, cfg.OllamaModel)

	// Repositories
	txRepository := repository.NewGormTransactionRepository(db)
	userRepository := repository.NewGormUserRepository(db)
	userSessionRepository := repository.NewGormUserSessionRepository(db)
	walletRepository := repository.NewGormWalletRepository(db)
	budgetRepository := repository.NewGormBudgetRepository(db)

	// Auth Use Cases
	registerUseCase := auth.NewRegisterUseCase(userRepository)
	loginUseCase := auth.NewLoginUseCase(userRepository, userSessionRepository)
	refreshUseCase := auth.NewRefreshTokenUseCase(userSessionRepository)
	authController := controller.NewAuthController(registerUseCase, loginUseCase, refreshUseCase, userRepository)

	// Wallet Use Cases
	createWalletUseCase := wallets.NewCreateWalletUseCase(walletRepository)
	updateWalletUseCase := wallets.NewUpdateWalletUseCase(walletRepository)
	deleteWalletUseCase := wallets.NewDeleteWalletUseCase(walletRepository)
	queryWalletUseCase := walletQuery.NewWalletQueryUseCase(walletRepository)
	walletController := controller.NewWalletController(createWalletUseCase, updateWalletUseCase, deleteWalletUseCase, queryWalletUseCase)

	// Transaction Use Cases
	createTxUseCase := txCmd.NewCreateTransactionUseCase(txRepository, walletRepository)
	updateTxUseCase := txCmd.NewUpdateTransactionUseCase(txRepository, walletRepository)
	deleteTxUseCase := txCmd.NewDeleteTransactionUseCase(txRepository, walletRepository)
	uploadEStatementUseCase := txCmd.NewUploadEStatementUseCase(txRepository, walletRepository)
	queryTxUseCase := txQuery.NewTransactionQueryUseCase(txRepository)
	txController := controller.NewTransactionController(createTxUseCase, updateTxUseCase, deleteTxUseCase, uploadEStatementUseCase, queryTxUseCase)

	// Budget Use Cases
	createBudgetUseCase := budgetCmd.NewCreateBudgetUseCase(budgetRepository)
	updateBudgetUseCase := budgetCmd.NewUpdateBudgetUseCase(budgetRepository)
	deleteBudgetUseCase := budgetCmd.NewDeleteBudgetUseCase(budgetRepository)
	queryBudgetUseCase := budgetQuery.NewBudgetQueryUseCase(budgetRepository)
	budgetController := controller.NewBudgetController(createBudgetUseCase, updateBudgetUseCase, deleteBudgetUseCase, queryBudgetUseCase)

	chatRepository := repository.NewGormChatRepository(db)

	// LLM Use Cases & Controller
	llmChatUseCase := llmQuery.NewChatStreamUseCase(llmService, chatRepository)
	llmAnalyzeUseCase := llmQuery.NewAnalyzeFinanceUseCase(txRepository, walletRepository, llmService)
	getChatSessionsUseCase := llmQuery.NewGetChatSessionsUseCase(chatRepository)
	getChatMessagesUseCase := llmQuery.NewGetChatMessagesUseCase(chatRepository)
	createChatSessionUseCase := llmQuery.NewCreateChatSessionUseCase(chatRepository)
	deleteChatSessionUseCase := llmQuery.NewDeleteChatSessionUseCase(chatRepository)

	llmController := controller.NewLLMController(
		llmChatUseCase,
		llmAnalyzeUseCase,
		getChatSessionsUseCase,
		getChatMessagesUseCase,
		createChatSessionUseCase,
		deleteChatSessionUseCase,
		llmService,
	)

	return &AppContainer{
		TxController:     txController,
		AuthController:   authController,
		WalletController: walletController,
		LLMController:    llmController,
		BudgetController: budgetController,
	}
}
