package controller

import (
	txCmd "mono-backend/internal/app/command/transactions"
	txQuery "mono-backend/internal/app/query/transactions"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	createTxUseCase         *txCmd.CreateTransactionUseCase
	updateTxUseCase         *txCmd.UpdateTransactionUseCase
	deleteTxUseCase         *txCmd.DeleteTransactionUseCase
	uploadEStatementUseCase *txCmd.UploadEStatementUseCase
	queryTxUseCase          *txQuery.TransactionQueryUseCase
}

func NewTransactionController(
	createTxUseCase *txCmd.CreateTransactionUseCase,
	updateTxUseCase *txCmd.UpdateTransactionUseCase,
	deleteTxUseCase *txCmd.DeleteTransactionUseCase,
	uploadEStatementUseCase *txCmd.UploadEStatementUseCase,
	queryTxUseCase *txQuery.TransactionQueryUseCase,
) *TransactionController {
	return &TransactionController{
		createTxUseCase:         createTxUseCase,
		updateTxUseCase:         updateTxUseCase,
		deleteTxUseCase:         deleteTxUseCase,
		uploadEStatementUseCase: uploadEStatementUseCase,
		queryTxUseCase:          queryTxUseCase,
	}
}

func (ctrl *TransactionController) getUserID(c *gin.Context) (string, bool) {
	val, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Unauthorized: missing user context",
		})
		return "", false
	}
	userID, ok := val.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "Unauthorized: invalid user ID format",
		})
		return "", false
	}
	return userID, true
}

// CreateManual godoc
// @Summary      Create manual transaction
// @Description  Create a new manual transaction with status PENDING and source MANUAL
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        transaction  body      transactions.CreateTransactionDTO  true  "Create Transaction DTO"
// @Success      201          {object}  map[string]interface{}
// @Failure      400          {object}  map[string]interface{}
// @Failure      401          {object}  map[string]interface{}
// @Failure      422          {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/manual [post]
func (ctrl *TransactionController) CreateManual(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	var dto txCmd.CreateTransactionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	tx, err := ctrl.createTxUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Manual transaction successfully recorded",
		"data":    tx,
	})
}

// Update godoc
// @Summary      Update transaction
// @Description  Update transaction details by ID (except reconciled ones)
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        id           path      string                      true  "Transaction ID"
// @Param        transaction  body      transactions.UpdateTransactionDTO  true  "Update Transaction DTO"
// @Success      200          {object}  map[string]interface{}
// @Failure      400          {object}  map[string]interface{}
// @Failure      401          {object}  map[string]interface{}
// @Failure      422          {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/{id} [put]
func (ctrl *TransactionController) Update(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "ID parameter is required",
		})
		return
	}

	var dto txCmd.UpdateTransactionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}
	dto.ID = id

	tx, err := ctrl.updateTxUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Transaction successfully updated",
		"data":    tx,
	})
}

// Delete godoc
// @Summary      Delete transaction
// @Description  Delete transaction by ID (except reconciled ones)
// @Tags         transactions
// @Produce      json
// @Param        id   path      string  true  "Transaction ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      422  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/{id} [delete]
func (ctrl *TransactionController) Delete(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "ID parameter is required",
		})
		return
	}

	err := ctrl.deleteTxUseCase.Execute(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Transaction successfully deleted",
	})
}

// UploadEStatement godoc
// @Summary      Upload bank e-statement (Mandiri CSV)
// @Description  Upload a Mandiri bank e-statement file to reconcile pending transactions and import new ones.
// @Tags         transactions
// @Accept       multipart/form-data
// @Produce      json
// @Param        wallet_id  formData  string  true  "Wallet ID"
// @Param        file       formData  file    true  "Mandiri CSV Statement File"
// @Success      200        {object}  transactions.UploadEStatementResponse
// @Failure      400        {object}  map[string]interface{}
// @Failure      401        {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/estatement/upload [post]
func (ctrl *TransactionController) UploadEStatement(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	walletID := c.PostForm("wallet_id")
	if walletID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "wallet_id form parameter is required",
		})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "file form parameter is required: " + err.Error(),
		})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Failed to open uploaded file: " + err.Error(),
		})
		return
	}
	defer file.Close()

	resp, err := ctrl.uploadEStatementUseCase.Execute(c.Request.Context(), userID, walletID, file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Bank statement successfully processed and reconciled",
		"data":    resp,
	})
}

// GetList godoc
// @Summary      Get transaction list
// @Description  Retrieve a paginated list of transactions
// @Tags         transactions
// @Produce      json
// @Param        page   query     int  false  "Page number (default: 1)"
// @Param        limit  query     int  false  "Limit per page (default: 10)"
// @Success      200    {object}  map[string]interface{}
// @Failure      401    {object}  map[string]interface{}
// @Failure      500    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions [get]
func (ctrl *TransactionController) GetList(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	list, err := ctrl.queryTxUseCase.GetList(c.Request.Context(), userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    list,
	})
}

// GetSummary godoc
// @Summary      Get monthly transaction summary
// @Description  Retrieve total income, total expense, and net balance for a given month
// @Tags         transactions
// @Produce      json
// @Param        month  query     string  true  "Month format (YYYY-MM)"
// @Success      200    {object}  map[string]interface{}
// @Failure      400    {object}  map[string]interface{}
// @Failure      401    {object}  map[string]interface{}
// @Failure      500    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/summary [get]
func (ctrl *TransactionController) GetSummary(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	month := c.Query("month")
	if month == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Parameter 'month' is required",
		})
		return
	}

	summary, err := ctrl.queryTxUseCase.GetMonthlySummary(c.Request.Context(), userID, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}

// GetStatistics godoc
// @Summary      Get transaction statistics
// @Description  Retrieve transaction statistics (total income, total expense, percentage changes, and weekly expenses) for a given month
// @Tags         transactions
// @Produce      json
// @Param        month  query     string  false  "Month format (YYYY-MM)"
// @Success      200    {object}  map[string]interface{}
// @Failure      400    {object}  map[string]interface{}
// @Failure      401    {object}  map[string]interface{}
// @Failure      500    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /transactions/statistics [get]
func (ctrl *TransactionController) GetStatistics(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	month := c.Query("month")
	stats, err := ctrl.queryTxUseCase.GetStatistics(c.Request.Context(), userID, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
