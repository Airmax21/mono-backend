package controller

import (
	"mono-backend/internal/app/command/auth"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	registerUseCase *auth.RegisterUseCase
	loginUseCase    *auth.LoginUseCase
	refreshUseCase  *auth.RefreshTokenUseCase
}

func NewAuthController(
	registerUseCase *auth.RegisterUseCase,
	loginUseCase *auth.LoginUseCase,
	refreshUseCase *auth.RefreshTokenUseCase,
) *AuthController {
	return &AuthController{
		registerUseCase: registerUseCase,
		loginUseCase:    loginUseCase,
		refreshUseCase:  refreshUseCase,
	}
}

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      auth.RegisterDTO  true  "Register Body"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Router       /auth/register [post]
func (ctrl *AuthController) Register(c *gin.Context) {
	var dto auth.RegisterDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	user, err := ctrl.registerUseCase.Execute(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "User registration successful",
		"data":    user,
	})
}

// Login godoc
// @Summary      User login
// @Description  Authenticate user and issue Access and Refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      auth.LoginDTO  true  "Login Body"
// @Success      200   {object}  auth.LoginResponse
// @Failure      400   {object}  map[string]interface{}
// @Router       /auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
	var dto auth.LoginDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	resp, err := ctrl.loginUseCase.Execute(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Login successful",
		"data":    resp,
	})
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Obtain a new access token using a valid refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      auth.RefreshTokenDTO  true  "Refresh Token Body"
// @Success      200   {object}  auth.RefreshTokenResponse
// @Failure      400   {object}  map[string]interface{}
// @Router       /auth/refresh [post]
func (ctrl *AuthController) Refresh(c *gin.Context) {
	var dto auth.RefreshTokenDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Input validation failed: " + err.Error(),
		})
		return
	}

	resp, err := ctrl.refreshUseCase.Execute(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Token successfully refreshed",
		"data":    resp,
	})
}
