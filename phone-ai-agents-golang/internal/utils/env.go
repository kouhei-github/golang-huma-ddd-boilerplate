package utils

import "os"

type EnvConfig struct{}

func NewEnvConfig() EnvConfig {
	return EnvConfig{}
}

func (e EnvConfig) GetEnv() string {
	return getEnvOrDefault("ENV", "development")
}

func (e EnvConfig) GetDbHost() string {
	return getEnvOrDefault("DB_HOST", "localhost")
}

func (e EnvConfig) GetDbPort() string {
	return getEnvOrDefault("DB_PORT", "5432")
}

func (e EnvConfig) GetDbUser() string {
	return getEnvOrDefault("DB_USER", "postgres")
}

func (e EnvConfig) GetDbPass() string {
	return getEnvOrDefault("DB_PASSWORD", "postgres")
}

func (e EnvConfig) GetDbName() string {
	return getEnvOrDefault("DB_NAME", "omakase")
}

func (e EnvConfig) GetDbSslMode() string {
	return getEnvOrDefault("DB_SSLMODE", "disable")
}

func (e EnvConfig) GetPort() string {
	return getEnvOrDefault("PORT", "8000")
}

// OpenAI configuration
func (e EnvConfig) GetOpenAIAPIKey() string {
	return os.Getenv("OPEN_AI_API_KEY")
}

// Admin API configuration
func (e EnvConfig) GetAdminXCompanyID() string {
	return os.Getenv("X_COMPANY_ID")
}

func (e EnvConfig) GetAdminXSystemID() string {
	return os.Getenv("X_SYSTEM_ID")
}

func (e EnvConfig) GetJwtSecret() string {
	return os.Getenv("JWT_SECRET")
}

func (e EnvConfig) GetFromEmail() string {
	return os.Getenv("FROM_EMAIL")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
