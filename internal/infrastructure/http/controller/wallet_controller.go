package controller

import (
	walletCmd "mono-backend/internal/app/command/wallets"
	walletQuery "mono-backend/internal/app/query/wallets"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WalletController struct {
	createWalletUseCase *walletCmd.CreateWalletUseCase
	updateWalletUseCase *walletCmd.UpdateWalletUseCase
	deleteWalletUseCase *walletCmd.DeleteWalletUseCase
	queryWalletUseCase  *walletQuery.WalletQueryUseCase
}

func NewWalletController(
	createWalletUseCase *walletCmd.CreateWalletUseCase,
	updateWalletUseCase *walletCmd.UpdateWalletUseCase,
	deleteWalletUseCase *walletCmd.DeleteWalletUseCase,
	queryWalletUseCase *walletQuery.WalletQueryUseCase,
) *WalletController {
	return &WalletController{
		createWalletUseCase: createWalletUseCase,
		updateWalletUseCase: updateWalletUseCase,
		deleteWalletUseCase: deleteWalletUseCase,
		queryWalletUseCase:  queryWalletUseCase,
	}
}

func (ctrl *WalletController) getUserID(c *gin.Context) (string, bool) {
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

// Create godoc
// @Summary      Create wallet
// @Description  Create a new wallet for the authenticated user
// @Tags         wallets
// @Accept       json
// @Produce      json
// @Param        wallet  body      wallets.CreateWalletDTO  true  "Create Wallet DTO"
// @Success      201     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]interface{}
// @Failure      401     {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /wallets [post]
func (ctrl *WalletController) Create(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	var dto walletCmd.CreateWalletDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	wallet, err := ctrl.createWalletUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Wallet successfully created",
		"data":    wallet,
	})
}

// Update godoc
// @Summary      Update wallet
// @Description  Update wallet name by ID
// @Tags         wallets
// @Accept       json
// @Produce      json
// @Param        id      path      string                   true  "Wallet ID"
// @Param        wallet  body      wallets.UpdateWalletDTO  true  "Update Wallet DTO"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]interface{}
// @Failure      401     {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /wallets/{id} [put]
func (ctrl *WalletController) Update(c *gin.Context) {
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

	var dto walletCmd.UpdateWalletDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}
	dto.ID = id

	wallet, err := ctrl.updateWalletUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Wallet successfully updated",
		"data":    wallet,
	})
}

// Delete godoc
// @Summary      Delete wallet
// @Description  Delete wallet by ID
// @Tags         wallets
// @Produce      json
// @Param        id   path      string  true  "Wallet ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /wallets/{id} [delete]
func (ctrl *WalletController) Delete(c *gin.Context) {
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

	err := ctrl.deleteWalletUseCase.Execute(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Wallet successfully deleted",
	})
}

// GetList godoc
// @Summary      Get wallet list
// @Description  Retrieve all wallets belonging to the authenticated user
// @Tags         wallets
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /wallets [get]
func (ctrl *WalletController) GetList(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	list, err := ctrl.queryWalletUseCase.GetList(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Nilai parameter page atau limit tidak valid",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    list,
	})
}

// GetByID godoc
// @Summary      Get wallet detail
// @Description  Retrieve wallet details by ID
// @Tags         wallets
// @Produce      json
// @Param        id   path      string  true  "Wallet ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /wallets/{id} [get]
func (ctrl *WalletController) GetByID(c *gin.Context) {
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

	wallet, err := ctrl.queryWalletUseCase.GetByID(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    wallet,
	})
}
