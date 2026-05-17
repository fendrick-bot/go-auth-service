package handlers

import (
	"log"
	"net/http"

	"github.com/fendrick-bot/go-auth-service/internal/models"
	"github.com/fendrick-bot/go-auth-service/internal/services"
	"github.com/fendrick-bot/go-auth-service/internal/utils"
	emailqueue "github.com/fendrick-bot/go-auth-service/pkg/email_queue"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	UserService              *services.UserService
	RefreshTokenService      *services.RefreshTokenService
	ResetTokenService        *services.ResetTokenService
	EmailVerificationService *services.EmailVerificationService
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️Invalid Input Data"})
		return
	}

	user, err := h.UserService.RegisterUser(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	err = h.EmailVerificationService.SendVerificationEmail(c, user)
	if err != nil {
		log.Println("⚠️ Unable to send verification email")
	}
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}
	user, err := h.UserService.LoginUser(c, req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	accessToken, err := utils.GenerateJWT(user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Failed to generate token"})
		return
	}

	// creating refresh token
	refreshToken, err := utils.GenerateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "⚠️ Unable to create refresh token"})
		return
	}
	// storing refresh token
	err = h.RefreshTokenService.StoreToken(c, user.Email, refreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "⚠️ Unable to store refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": accessToken, "refresh_token": refreshToken})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	email := c.GetString("userEmail")
	role := c.GetString("userRole")

	c.JSON(http.StatusOK, gin.H{
		"email": email,
		"role":  role,
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {

	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid Request"})
		return
	}

	// Check if the refresh token is valid
	userEmail, err := h.RefreshTokenService.IsTokenValid(c, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Could not validate refresh token"})
		return
	}
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "⚠️ Invalid refresh token"})
		return
	}

	// finding user by email
	user, err := h.UserService.GetUserByEmail(c, userEmail)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ User not found!"})
		return
	}

	newAccessToken, err := utils.GenerateJWT(user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ could not generate new token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": newAccessToken})
}

func (h *AuthHandler) RequestPasswordReset(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid request"})
		return
	}

	// check if user exists
	user, err := h.UserService.GetUserByEmail(c, req.Email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "⚠️ User not found"})
		return
	}

	// generate reset token
	resetToken, err := utils.GenerateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Failed to create reset token"})
		return
	}
	h.ResetTokenService.StoreResetToken(c, req.Email, resetToken)

	// send token to email
	emailqueue.EnqueueEmail(emailqueue.EmailJob{
		To:           user.Email,
		RecieverName: user.Username,
		Token:        resetToken,
		Type:         "reset",
	})
	// err = utils.SendResetEmail(user.Username, user.Email, resetToken, )
	// if err != nil {
	// 	return
	// }

	c.JSON(http.StatusOK, gin.H{"message": "✅ Reset email sent", "token ": resetToken})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Token       string `json:"token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid Request"})
		return
	}

	userEmail, err := h.ResetTokenService.IsResetTokenValid(c, req.Token)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid or expired token"})
		return
	}

	hashed, _ := utils.HashPassword(req.NewPassword)

	err = h.UserService.UpdateUserPassword(c, userEmail, hashed)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Failed to update password", "msg": err})
		return
	}
	h.ResetTokenService.DeleteResetToken(c, req.Token)

	c.JSON(http.StatusOK, gin.H{"message": "✅ Password reset successful"})
}

func (h *AuthHandler) RequestEmailVerification(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid request"})
		return
	}

	// check if user exists
	user, err := h.UserService.GetUserByEmail(c, req.Email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "⚠️ User not found"})
		return
	}

	err = h.EmailVerificationService.SendVerificationEmail(c, user)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "✅ Verfication email sent"})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid Input"})
		return
	}

	userEmail, err := h.EmailVerificationService.ValidateEmailToken(c, req.Token)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Invalid or expired token"})
		return
	}
	if err := h.UserService.MarkUserVerified(c, userEmail); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Unable to update user verification"})
	}
	h.EmailVerificationService.DeleteVerificationToken(c, req.Token)

	c.JSON(http.StatusOK, gin.H{"message": "✅ Email verification successfull"})
}
