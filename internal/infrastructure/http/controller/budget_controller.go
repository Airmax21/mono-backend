package controller

import (
	budgetCmd "mono-backend/internal/app/command/budgets"
	budgetQuery "mono-backend/internal/app/query/budgets"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BudgetController struct {
	createBudgetUseCase *budgetCmd.CreateBudgetUseCase
	updateBudgetUseCase *budgetCmd.UpdateBudgetUseCase
	deleteBudgetUseCase *budgetCmd.DeleteBudgetUseCase
	queryBudgetUseCase  *budgetQuery.BudgetQueryUseCase
}

func NewBudgetController(
	createBudgetUseCase *budgetCmd.CreateBudgetUseCase,
	updateBudgetUseCase *budgetCmd.UpdateBudgetUseCase,
	deleteBudgetUseCase *budgetCmd.DeleteBudgetUseCase,
	queryBudgetUseCase *budgetQuery.BudgetQueryUseCase,
) *BudgetController {
	return &BudgetController{
		createBudgetUseCase: createBudgetUseCase,
		updateBudgetUseCase: updateBudgetUseCase,
		deleteBudgetUseCase: deleteBudgetUseCase,
		queryBudgetUseCase:  queryBudgetUseCase,
	}
}

func (ctrl *BudgetController) getUserID(c *gin.Context) (string, bool) {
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

func (ctrl *BudgetController) Create(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	var dto budgetCmd.CreateBudgetDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	budget, err := ctrl.createBudgetUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Budget successfully created",
		"data":    budget,
	})
}

func (ctrl *BudgetController) Update(c *gin.Context) {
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

	var dto budgetCmd.UpdateBudgetDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}
	dto.ID = id

	budget, err := ctrl.updateBudgetUseCase.Execute(c.Request.Context(), userID, dto)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Budget successfully updated",
		"data":    budget,
	})
}

func (ctrl *BudgetController) Delete(c *gin.Context) {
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

	err := ctrl.deleteBudgetUseCase.Execute(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Budget successfully deleted",
	})
}

func (ctrl *BudgetController) GetList(c *gin.Context) {
	userID, ok := ctrl.getUserID(c)
	if !ok {
		return
	}

	list, err := ctrl.queryBudgetUseCase.GetList(c.Request.Context(), userID)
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

func (ctrl *BudgetController) GetByID(c *gin.Context) {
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

	budget, err := ctrl.queryBudgetUseCase.GetByID(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Budget not found: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    budget,
	})
}
