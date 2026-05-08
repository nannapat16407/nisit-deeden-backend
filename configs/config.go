package configs

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Port                  string `mapstructure:"PORT"`
	PostgresHost          string `mapstructure:"POSTGRES_HOST"`
	PostgresUser          string `mapstructure:"POSTGRES_USER"`
	PostgresPassword      string `mapstructure:"POSTGRES_PASSWORD"`
	PostgresDB            string `mapstructure:"POSTGRES_DB"`
	PostgresPort          string `mapstructure:"POSTGRES_PORT"`
	Schema                string `mapstructure:"SCHEMA"`
	UseDocker             bool   `mapstructure:"USE_DOCKER"`
	Region                string `mapstructure:"AWS_REGION"`
	BucketName            string `mapstructure:"AWS_S3_BUCKET"`
	AWS_ACCESS_KEY_ID     string `mapstructure:"AWS_ACCESS_KEY_ID"`
	AWS_SECRET_ACCESS_KEY string `mapstructure:"AWS_SECRET_ACCESS_KEY"`
	AWSEndpointURL        string `mapstructure:"AWS_ENDPOINT_URL"`
	AWSPublicEndpointURL  string `mapstructure:"AWS_PUBLIC_ENDPOINT_URL"`
	FrontendURL           string `mapstructure:"FRONTEND_URL"`
	AllowedOrigins        string `mapstructure:"ALLOWED_ORIGINS"`
	CookieSameSite        string `mapstructure:"COOKIE_SAME_SITE"`

	// JWT Configuration
	JWTSecret     string `mapstructure:"JWT_SECRET"`
	JWTExpiration string `mapstructure:"JWT_EXPIRATION"`
	JWTIssuer     string `mapstructure:"JWT_ISSUER"`

	// Google OAuth Configuration
	GoogleOAuth GoogleOAuthConfig `mapstructure:",squash"`

	// SMTP Configuration
	SMTPHost     string `mapstructure:"SMTP_HOST"`
	SMTPPort     string `mapstructure:"SMTP_PORT"`
	SMTPUsername string `mapstructure:"SMTP_USERNAME"`
	SMTPPassword string `mapstructure:"SMTP_PASSWORD"`
	SMTPFrom     string `mapstructure:"SMTP_FROM"`
}

type GoogleOAuthConfig struct {
	ClientID     string `mapstructure:"GOOGLE_CLIENT_ID"`
	ClientSecret string `mapstructure:"GOOGLE_CLIENT_SECRET"`
	RedirectURL  string `mapstructure:"GOOGLE_REDIRECT_URL"`
}

func ProvideConfig() *Config {
	config := &Config{}
	viper.SetConfigFile(".env")

	// Read .env file if exists (local dev). In K8s/Docker, env vars are injected directly.
	_ = viper.ReadInConfig()

	// Explicitly bind each env key — required for viper.Unmarshal() to read K8s-injected env vars.
	// viper.AutomaticEnv() alone does NOT work with Unmarshal (known Viper issue).
	for _, key := range []string{
		"PORT",
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB",
		"SCHEMA", "USE_DOCKER",
		"FRONTEND_URL", "ALLOWED_ORIGINS", "COOKIE_SAME_SITE",
		"JWT_SECRET", "JWT_EXPIRATION", "JWT_ISSUER",
		"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REDIRECT_URL",
		"AWS_REGION", "AWS_S3_BUCKET", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_ENDPOINT_URL", "AWS_PUBLIC_ENDPOINT_URL",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USERNAME", "SMTP_PASSWORD", "SMTP_FROM",
	} {
		viper.BindEnv(key) //nolint:errcheck
	}

	if err := viper.Unmarshal(config); err != nil {
		log.Fatalln("Unable to decode into struct", err)
	}

	// viper squash + BindEnv doesn't always work for nested structs.
	if v := os.Getenv("FRONTEND_URL"); v != "" {
		config.FrontendURL = v
	}
	if v := os.Getenv("ALLOWED_ORIGINS"); v != "" {
		config.AllowedOrigins = v
	}
	if v := os.Getenv("GOOGLE_CLIENT_ID"); v != "" {
		config.GoogleOAuth.ClientID = v
	}
	if v := os.Getenv("GOOGLE_CLIENT_SECRET"); v != "" {
		config.GoogleOAuth.ClientSecret = v
	}
	if v := os.Getenv("GOOGLE_REDIRECT_URL"); v != "" {
		config.GoogleOAuth.RedirectURL = v
	}

	log.Printf("Config loaded: FrontendURL=%s, RedirectURL=%s, CookieSameSite=%s",
		config.FrontendURL, config.GoogleOAuth.RedirectURL, config.CookieSameSite)

	return config
}
