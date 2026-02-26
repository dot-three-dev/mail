package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

var (
	instance *Config
	once     sync.Once
)

type Config struct {
	Service     ServiceConfig   `yaml:"service" json:"service"`
	Database    DatabaseConfig  `yaml:"database" json:"database"`
	Log         LogConfig       `yaml:"log" json:"log"`
	Security    SecurityConfig  `yaml:"security" json:"security"`
	RateLimit   RateLimitConfig `yaml:"rate_limit" json:"rate_limit"`
	Features    FeatureFlags    `yaml:"features" json:"features"`
	Themes      ThemeConfig     `yaml:"themes" json:"themes"`
	Environment string          `yaml:"-" json:"-"`
}

type ServiceConfig struct {
	Name        string `yaml:"name" json:"name"`
	Host        string `yaml:"host" json:"host"`
	Port        int    `yaml:"port" json:"port"`
	Version     string `yaml:"version" json:"version"`
	Environment string `yaml:"environment" json:"environment"`
}

type DatabaseConfig struct {
	Type        string `yaml:"type" json:"type"`
	Path        string `yaml:"path" json:"path"`
	URL         string `yaml:"url" json:"url"`
	MaxConns    int    `yaml:"max_conns" json:"max_conns"`
	MinConns    int    `yaml:"min_conns" json:"min_conns"`
	IdleTimeout int    `yaml:"idle_timeout" json:"idle_timeout"`
}

type LogConfig struct {
	Level      string `yaml:"level" json:"level"`
	Format     string `yaml:"format" json:"format"`
	Output     string `yaml:"output" json:"output"`
	EnableFile bool   `yaml:"enable_file" json:"enable_file"`
	FilePath   string `yaml:"file_path" json:"file_path"`
}

type SecurityConfig struct {
	JWT      JWTConfig      `yaml:"jwt" json:"jwt"`
	Password PasswordConfig `yaml:"password" json:"password"`
	CORS     CORSConfig     `yaml:"cors" json:"cors"`
	CSRF     CSRFConfig     `yaml:"csrf" json:"csrf"`
}

type JWTConfig struct {
	Secret        string `yaml:"secret" json:"secret"`
	AccessExpiry  int    `yaml:"access_expiry" json:"access_expiry"`
	RefreshExpiry int    `yaml:"refresh_expiry" json:"refresh_expiry"`
	Algorithm     string `yaml:"algorithm" json:"algorithm"`
	Issuer        string `yaml:"issuer" json:"issuer"`
}

type PasswordConfig struct {
	Algorithm      string `yaml:"algorithm" json:"algorithm"`
	MinLength      int    `yaml:"min_length" json:"min_length"`
	RequireUpper   bool   `yaml:"require_upper" json:"require_upper"`
	RequireLower   bool   `yaml:"require_lower" json:"require_lower"`
	RequireNumber  bool   `yaml:"require_number" json:"require_number"`
	RequireSpecial bool   `yaml:"require_special" json:"require_special"`
	Iterations     int    `yaml:"iterations" json:"iterations"`
	Memory         int    `yaml:"memory" json:"memory"`
	Parallelism    int    `yaml:"parallelism" json:"parallelism"`
}

type CORSConfig struct {
	Enabled          bool     `yaml:"enabled" json:"enabled"`
	AllowOrigins     []string `yaml:"allow_origins" json:"allow_origins"`
	AllowMethods     []string `yaml:"allow_methods" json:"allow_methods"`
	AllowHeaders     []string `yaml:"allow_headers" json:"allow_headers"`
	ExposeHeaders    []string `yaml:"expose_headers" json:"expose_headers"`
	AllowCredentials bool     `yaml:"allow_credentials" json:"allow_credentials"`
	MaxAge           int      `yaml:"max_age" json:"max_age"`
}

type CSRFConfig struct {
	Enabled        bool   `yaml:"enabled" json:"enabled"`
	CookieName     string `yaml:"cookie_name" json:"cookie_name"`
	CookieSecure   bool   `yaml:"cookie_secure" json:"cookie_secure"`
	CookieHttpOnly bool   `yaml:"cookie_http_only" json:"cookie_http_only"`
	HeaderName     string `yaml:"header_name" json:"header_name"`
}

type RateLimitConfig struct {
	Enabled        bool                     `yaml:"enabled" json:"enabled"`
	RequestsPerMin int                      `yaml:"requests_per_min" json:"requests_per_min"`
	Burst          int                      `yaml:"burst" json:"burst"`
	ByIP           bool                     `yaml:"by_ip" json:"by_ip"`
	ByAPIKey       bool                     `yaml:"by_api_key" json:"by_api_key"`
	Whitelist      []string                 `yaml:"whitelist" json:"whitelist"`
	Endpoints      map[string]EndpointLimit `yaml:"endpoints" json:"endpoints"`
}

type EndpointLimit struct {
	RequestsPerMin int `yaml:"requests_per_min" json:"requests_per_min"`
	Burst          int `yaml:"burst" json:"burst"`
}

type FeatureFlags struct {
	MarketingModule     bool `yaml:"marketing_module" json:"marketing_module"`
	TransactionalModule bool `yaml:"transactional_module" json:"transactional_module"`
	DomainManagement    bool `yaml:"domain_management" json:"domain_management"`
	APIAccess           bool `yaml:"api_access" json:"api_access"`
	TwoFactorAuth       bool `yaml:"two_factor_auth" json:"two_factor_auth"`
	SSO                 bool `yaml:"sso" json:"sso"`
	Webhooks            bool `yaml:"webhooks" json:"webhooks"`
	Analytics           bool `yaml:"analytics" json:"analytics"`
	OpenTracking        bool `yaml:"open_tracking" json:"open_tracking"`
	ClickTracking       bool `yaml:"click_tracking" json:"click_tracking"`
	DKIMSigning         bool `yaml:"dkim_signing" json:"dkim_signing"`
	WarmupMode          bool `yaml:"warmup_mode" json:"warmup_mode"`
}

type ThemeConfig struct {
	Current   string            `yaml:"current" json:"current"`
	Variables map[string]string `yaml:"variables" json:"variables"`
	Paths     []string          `yaml:"paths"`
}

func Get() *Config {
	once.Do(func() {
		instance = Load()
	})
	return instance
}

func Load(configPath ...string) *Config {
	cfg := &Config{
		Service: ServiceConfig{
			Name:    "d3-mail",
			Host:    "0.0.0.0",
			Port:    8080,
			Version: "1.0.0",
		},
		Database: DatabaseConfig{
			Type:        "libsql",
			Path:        "./data/db",
			MaxConns:    10,
			MinConns:    2,
			IdleTimeout: 300,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		Security: SecurityConfig{
			JWT: JWTConfig{
				AccessExpiry:  900,
				RefreshExpiry: 604800,
				Algorithm:     "HS256",
				Issuer:        "d3-mail",
			},
			Password: PasswordConfig{
				Algorithm:      "argon2",
				MinLength:      8,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: false,
				Iterations:     3,
				Memory:         65536,
				Parallelism:    4,
			},
			CORS: CORSConfig{
				Enabled:          true,
				AllowOrigins:     []string{"http://localhost:3000"},
				AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
				AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
				AllowCredentials: true,
				MaxAge:           86400,
			},
			CSRF: CSRFConfig{
				Enabled:        true,
				CookieName:     "d3-csrf",
				CookieSecure:   true,
				CookieHttpOnly: true,
				HeaderName:     "X-CSRF-Token",
			},
		},
		RateLimit: RateLimitConfig{
			Enabled:        true,
			RequestsPerMin: 60,
			Burst:          10,
			ByIP:           true,
			ByAPIKey:       true,
		},
		Features: FeatureFlags{
			MarketingModule:     true,
			TransactionalModule: true,
			DomainManagement:    true,
			APIAccess:           true,
			TwoFactorAuth:       false,
			SSO:                 false,
			Webhooks:            true,
			Analytics:           true,
			OpenTracking:        true,
			ClickTracking:       true,
			DKIMSigning:         true,
			WarmupMode:          false,
		},
		Themes: ThemeConfig{
			Current: "default",
			Variables: map[string]string{
				"color-primary":    "#3b82f6",
				"color-secondary":  "#6366f1",
				"color-success":    "#22c55e",
				"color-warning":    "#f59e0b",
				"color-error":      "#ef4444",
				"color-background": "#ffffff",
				"color-surface":    "#f9fafb",
				"color-text":       "#111827",
				"color-text-muted": "#6b7280",
				"color-border":     "#e5e7eb",
				"font-family":      "system-ui, -apple-system, sans-serif",
				"font-size-base":   "16px",
				"border-radius":    "6px",
				"spacing-unit":     "4px",
			},
			Paths: []string{"./static/css/themes"},
		},
		Environment: getEnv("D3_ENVIRONMENT", "development"),
	}

	if len(configPath) > 0 {
		if err := LoadFromFile(cfg, configPath[0]); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to load config from %s: %v\n", configPath[0], err)
		}
	} else {
		defaultPaths := []string{
			"./config.yaml",
			"./configs/config.yaml",
			"/etc/d3-mail/config.yaml",
		}
		for _, path := range defaultPaths {
			if err := LoadFromFile(cfg, path); err == nil {
				break
			}
		}
	}

	applyEnvOverrides(cfg)

	return cfg
}

func LoadFromFile(cfg *Config, path string) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, cfg)
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("D3_SERVICE_NAME"); v != "" {
		cfg.Service.Name = v
	}
	if v := os.Getenv("D3_SERVICE_HOST"); v != "" {
		cfg.Service.Host = v
	}
	if v := os.Getenv("D3_SERVICE_PORT"); v != "" {
		if port, err := parsePort(v); err == nil {
			cfg.Service.Port = port
		}
	}
	if v := os.Getenv("D3_DB_TYPE"); v != "" {
		cfg.Database.Type = v
	}
	if v := os.Getenv("D3_DB_PATH"); v != "" {
		cfg.Database.Path = v
	}
	if v := os.Getenv("D3_DB_URL"); v != "" {
		cfg.Database.URL = v
	}
	if v := os.Getenv("D3_LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}
	if v := os.Getenv("D3_JWT_SECRET"); v != "" {
		cfg.Security.JWT.Secret = v
	}
	if v := os.Getenv("D3_JWT_SECRET_FILE"); v != "" {
		if data, err := os.ReadFile(filepath.Clean(v)); err == nil {
			cfg.Security.JWT.Secret = string(data)
		}
	}
	if v := os.Getenv("D3_RATE_LIMIT"); v != "" {
		cfg.RateLimit.Enabled = v == "true"
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parsePort(s string) (int, error) {
	var port int
	_, err := fmt.Sscanf(s, "%d", &port)
	return port, err
}

func (c *Config) GetServiceAddr() string {
	return fmt.Sprintf("%s:%d", c.Service.Host, c.Service.Port)
}

func (c *Config) GetDatabaseURL() string {
	if c.Database.URL != "" {
		return c.Database.URL
	}
	if c.Database.Type == "libsql" || c.Database.Type == "sqlite" {
		return "file:" + c.Database.Path
	}
	return ""
}
