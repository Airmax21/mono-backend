package controller

import (
	"mono-backend/internal/app/command/auth"
	"mono-backend/internal/domain"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	registerUseCase *auth.RegisterUseCase
	loginUseCase    *auth.LoginUseCase
	refreshUseCase  *auth.RefreshTokenUseCase
	userRepo        domain.UserRepository
}

func NewAuthController(
	registerUseCase *auth.RegisterUseCase,
	loginUseCase *auth.LoginUseCase,
	refreshUseCase *auth.RefreshTokenUseCase,
	userRepo domain.UserRepository,
) *AuthController {
	return &AuthController{
		registerUseCase: registerUseCase,
		loginUseCase:    loginUseCase,
		refreshUseCase:  refreshUseCase,
		userRepo:        userRepo,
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

// UploadProfilePhoto godoc
// @Summary      Upload profile photo
// @Description  Upload an image file as user profile photo
// @Tags         auth
// @Accept       multipart/form-data
// @Produce      json
// @Param        photo  formData  file  true  "Profile Photo File"
// @Success      200    {object}  map[string]interface{}
// @Failure      400    {object}  map[string]interface{}
// @Failure      401    {object}  map[string]interface{}
// @Router       /auth/profile-photo [post]
func (ctrl *AuthController) UploadProfilePhoto(c *gin.Context) {
	userIDStr, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "unauthorized"})
		return
	}
	userID := userIDStr.(string)

	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "photo file is required"})
		return
	}

	// Make sure upload directory exists
	uploadDir := "./uploads/profile_photos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to create upload directory"})
		return
	}

	// Build file name: userId + original extension
	ext := filepath.Ext(file.Filename)
	fileName := userID + ext
	filePath := filepath.Join(uploadDir, fileName)

	// Save file
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to save photo"})
		return
	}

	// Update user in DB
	user, err := ctrl.userRepo.FindByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "user not found"})
		return
	}

	// Relative path to serve as static
	photoURL := "/uploads/profile_photos/" + fileName
	user.ProfilePhoto = photoURL
	
	if err := ctrl.userRepo.Save(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to update user profile photo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profile photo uploaded successfully",
		"data": gin.H{
			"profile_photo": photoURL,
		},
	})
}

// GetProfile godoc
// @Summary      Get current user profile
// @Description  Get currently logged-in user profile details
// @Tags         auth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/profile [get]
func (ctrl *AuthController) GetProfile(c *gin.Context) {
	userIDStr, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "unauthorized"})
		return
	}
	userID := userIDStr.(string)

	user, err := ctrl.userRepo.FindByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}
