package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

type Config struct {
	Port      string
	JWTSecret string
}
type EmailConfig struct {
	SenderName     string
	SenderEmail    string
	SendGridAPIKey string
}

var AuthConfig *Config
var EmailAuthConfig *EmailConfig
var GoogleOAuthConfig *oauth2.Config
var GithubOAuthConfig *oauth2.Config

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("⚠️No .env is found, Using environment")
		return
	}
	AuthConfig = &Config{
		Port:      getEnv("PORT", "8080"),
		JWTSecret: getEnv("JWTSECRET", "TEMP-FENDRICK"), // Temporary secret if env not found
	}
	EmailAuthConfig = &EmailConfig{
		SenderName:     getEnv("SENDGRID_SENDER_NAME", "Go Auth"),
		SenderEmail:    getEnv("SENDGRID_SENDER_EMAIL", ""),
		SendGridAPIKey: getEnv("SENDGRID_API_KEY", ""),
	}

	GoogleOAuthConfig = &oauth2.Config{
		ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/auth/callback/google"),
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}

	GithubOAuthConfig = &oauth2.Config{
		ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		RedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/auth/callback/github"),
		Scopes:       []string{"user:email"},
		Endpoint:     github.Endpoint,
	}

}
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
