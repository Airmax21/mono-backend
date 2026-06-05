package llm

import (
	"context"
	"fmt"
	"mono-backend/internal/domain"
	"strings"
	"time"
)

type AnalyzeFinanceUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
	llmService domain.LLMService
}

func NewAnalyzeFinanceUseCase(
	txRepo domain.TransactionRepository,
	walletRepo domain.WalletRepository,
	llmService domain.LLMService,
) *AnalyzeFinanceUseCase {
	return &AnalyzeFinanceUseCase{
		txRepo:     txRepo,
		walletRepo: walletRepo,
		llmService: llmService,
	}
}

func (uc *AnalyzeFinanceUseCase) Execute(
	ctx context.Context,
	userID string,
	startDateStr string,
	endDateStr string,
	modelOverride string,
	onChunk func(domain.LLMResponseChunk) error,
) error {
	// 1. Fetch user wallets
	wallets, err := uc.walletRepo.FindAll(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to fetch wallets: %w", err)
	}

	// 2. Parse date range filters (default to last 30 days)
	var start, end time.Time
	if startDateStr != "" {
		start, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			return fmt.Errorf("invalid startDate format (use YYYY-MM-DD): %w", err)
		}
	} else {
		start = time.Now().AddDate(0, -1, 0)
	}

	if endDateStr != "" {
		end, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return fmt.Errorf("invalid endDate format (use YYYY-MM-DD): %w", err)
		}
	} else {
		end = time.Now()
	}

	// 3. Fetch user transactions filtered by date range
	txs, err := uc.txRepo.FindByDateRange(ctx, userID, start, end)
	if err != nil {
		return fmt.Errorf("failed to fetch transactions: %w", err)
	}

	// 4. Construct financial context prompt
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Analysis Period: %s to %s\n\n", start.Format("2006-01-02"), end.Format("2006-01-02")))

	builder.WriteString("### Wallets:\n")
	if len(wallets) == 0 {
		builder.WriteString("- No wallets found. Please recommend creating a wallet first.\n")
	} else {
		for _, w := range wallets {
			builder.WriteString(fmt.Sprintf("- **%s**: Balance %.2f\n", w.Name, w.Balance))
		}
	}

	builder.WriteString("\n### Transactions in this period:\n")
	if len(txs) == 0 {
		builder.WriteString("- No transactions recorded in this period. Please prompt me to log some manual transactions.\n")
	} else {
		for _, tx := range txs {
			builder.WriteString(fmt.Sprintf("- [%s] **%s**: %.2f | Category: %s | Description: %s\n",
				tx.CreatedAt.Format("2006-01-02"), tx.Type, tx.Amount, tx.Category, tx.Description))
		}
	}

	builder.WriteString("\n### Task:\n")
	builder.WriteString("Please analyze my transaction patterns and wallet balances for this specific period. ")
	builder.WriteString("Provide a friendly financial review. Specifically:\n")
	builder.WriteString("1. Summarize my financial health based on income vs expenses in this period.\n")
	builder.WriteString("2. Identify high-spending categories or areas of concern.\n")
	builder.WriteString("3. Provide 3-5 concrete, actionable tips on how I can save money based on my data.\n")
	builder.WriteString("Be supportive, motivating, and keep the recommendations clear.")

	req := domain.LLMChatRequest{
		Model: modelOverride,
		Messages: []domain.LLMMessage{
			{
				Role: "system",
				Content: "You are Mono Finance Assistant, a helpful and expert AI financial advisor. " +
					"Your goal is to help users manage their money, identify spending behavior, and suggest realistic ways to save. " +
					"Always respond using markdown. Keep your tone encouraging and professional.",
			},
			{
				Role: "user",
				Content: builder.String(),
			},
		},
	}

	return uc.llmService.ChatStream(ctx, req, onChunk)
}
