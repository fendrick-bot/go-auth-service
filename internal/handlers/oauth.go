package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/fendrick-bot/go-auth-service/internal/config"
	"github.com/fendrick-bot/go-auth-service/internal/services"
	"github.com/fendrick-bot/go-auth-service/internal/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

type OAuthHandler struct {
	UserService         *services.UserService
	RefreshTokenService *services.RefreshTokenService
}

func (oa *OAuthHandler) GoogleLogin(c *gin.Context) {
	url := config.GoogleOAuthConfig.AuthCodeURL("state-token")
	// url += "&access_type=offline"
	// url += "&prompt=consent"
	// url += "&scope=" + config.GoogleOAuthConfig.Scopes[0] + " true"
	// if len(config.GoogleOAuthConfig.Scopes) > 1 {
	// 	for _, scope := range config.GoogleOAuthConfig.Scopes[1:] {
	// 		url += " " + scope
	// 	}
	// }
	c.Redirect(http.StatusTemporaryRedirect, url)
}
func (oa *OAuthHandler) GithubLogin(c *gin.Context) {
	url := config.GithubOAuthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.SetAuthURLParam(config.GithubOAuthConfig.Scopes[0], "true"))
	if len(config.GithubOAuthConfig.Scopes) > 1 {
		for _, scope := range config.GithubOAuthConfig.Scopes[1:] {
			url += " " + scope
		}
	}
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (oa *OAuthHandler) GoogleCallback(c *gin.Context) {
	code := c.Query("code")
	token, err := config.GoogleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Failed to exchange google auth token"})
		return
	}

	client := config.GoogleOAuthConfig.Client(context.Background(), token)

	res, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Faild to fetch user info from google"})
		return
	}
	defer res.Body.Close()

	var userInfo struct {
		Email string `json:"Email"`
		Name  string `json:"name"`
	}
	json.NewDecoder(res.Body).Decode(&userInfo)

	user := oa.UserService.FindOrCreateUserByEmail(c, userInfo.Email, userInfo.Name)

	jwtToken, err := utils.GenerateJWT(user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Unable to create token"})
	}
	c.JSON(http.StatusOK, gin.H{"token": jwtToken})
}

func (oa *OAuthHandler) GithubCallback(c *gin.Context) {
	code := c.Query("code")
	token, err := config.GithubOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "⚠️ Failed to exchange Github auth token"})
		return
	}

	client := config.GithubOAuthConfig.Client(context.Background(), token)
	// Fetch user info from Github
	res, err := client.Get("https://api.github.com/user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Failed to fetch user info from Github"})
		return
	}
	defer res.Body.Close()

	var userInfo struct {
		Email string `json:"email"`
		Name  string `json:"name"`
		Login string `json:"login"`
	}
	json.NewDecoder(res.Body).Decode(&userInfo)
	if userInfo.Email == "" {

		res, err = client.Get("https://api.github.com/user/emails")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Failed to fetch user emails from Github"})
			return
		}
		defer res.Body.Close()

		var emails []struct {
			Email string `json:"email"`
		}
		json.NewDecoder(res.Body).Decode(&emails)
		if len(emails) > 0 {
			userInfo.Email = emails[0].Email
		}
	}
	if userInfo.Email == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ No email found in Github user info"})
		return
	}

	if userInfo.Name == "" {
		userInfo.Name = userInfo.Login
	}
	if userInfo.Login == "" {
		userInfo.Login = userInfo.Email
	}

	user := oa.UserService.FindOrCreateUserByEmail(c, userInfo.Email, userInfo.Name)

	jwtToken, err := utils.GenerateJWT(user.Email, string(user.Role))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "⚠️ Unable to create token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": jwtToken})
}
