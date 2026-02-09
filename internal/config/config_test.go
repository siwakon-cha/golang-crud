package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: &Config{
				App: AppConfig{
					Port: "8080",
				},
				Database: DatabaseConfig{
					Host:     "localhost",
					Database: "test_db",
				},
			},
			wantErr: false,
		},
		{
			name: "missing port",
			config: &Config{
				App: AppConfig{
					Port: "",
				},
				Database: DatabaseConfig{
					Host:     "localhost",
					Database: "test_db",
				},
			},
			wantErr: true,
			errMsg:  "APP_PORT is required",
		},
		{
			name: "missing db host",
			config: &Config{
				App: AppConfig{
					Port: "8080",
				},
				Database: DatabaseConfig{
					Host:     "",
					Database: "test_db",
				},
			},
			wantErr: true,
			errMsg:  "DB_HOST is required",
		},
		{
			name: "missing db name",
			config: &Config{
				App: AppConfig{
					Port: "8080",
				},
				Database: DatabaseConfig{
					Host:     "localhost",
					Database: "",
				},
			},
			wantErr: true,
			errMsg:  "DB_NAME is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		expected    bool
	}{
		{
			name:        "production environment",
			environment: "production",
			expected:    true,
		},
		{
			name:        "development environment",
			environment: "development",
			expected:    false,
		},
		{
			name:        "staging environment",
			environment: "staging",
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				App: AppConfig{
					Environment: tt.environment,
				},
			}
			assert.Equal(t, tt.expected, cfg.IsProduction())
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "env variable exists",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "env variable not exists - use default",
			key:          "NON_EXISTENT_KEY",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		expected     int
	}{
		{
			name:         "valid int value",
			key:          "TEST_PORT",
			defaultValue: 8080,
			envValue:     "3000",
			expected:     3000,
		},
		{
			name:         "invalid int value - use default",
			key:          "TEST_PORT_INVALID",
			defaultValue: 8080,
			envValue:     "invalid",
			expected:     8080,
		},
		{
			name:         "env not set - use default",
			key:          "TEST_PORT_NOT_SET",
			defaultValue: 8080,
			envValue:     "",
			expected:     8080,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnvAsInt(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}
