# D3-Mail Configuration Reference

## Overview

D3-Mail uses a YAML-based configuration system that supports environment variable overrides. Each service has its own configuration file.

## Configuration File Locations

1. `./config.yaml` (project root)
2. `./configs/config.yaml` (configs directory)
3. `/etc/d3-mail/config.yaml` (system-wide)

## Environment Variable Override

Any configuration value can be overridden via environment variables using the pattern:

```bash
D3_<SECTION>_<KEY>=value
```

Example:
```bash
D3_SERVICE_PORT=8081
D3_JWT_SECRET=your-secret-key
D3_DB_PATH=/data/db
```

## Full Configuration Reference

### Service Configuration

```yaml
service:
  name: string          # Service name (default: d3-mail)
  host: string          # Host to bind to (default: 0.0.0.0)
  port: int            # Port to listen on (default: 8080)
  version: string      # Service version (default: 1.0.0)
  environment: string  # Environment: development|production (default: development)
```

### Database Configuration

```yaml
database:
  type: string         # Database type: libsql|sqlite (default: libsql)
  path: string         # Path to database file (default: ./data/db)
  url: string         # Connection URL for remote databases
  max_conns: int      # Maximum connections (default: 10)
  min_conns: int      # Minimum idle connections (default: 2)
  idle_timeout: int   # Idle timeout in seconds (default: 300)
```

### Logging Configuration

```yaml
log:
  level: string        # Log level: debug|info|warn|error (default: info)
  format: string      # Output format: text|json (default: json)
  output: string      # Output destination: stdout|file (default: stdout)
  enable_file: bool   # Enable file logging (default: false)
  file_path: string   # Log file path (default: ./logs/app.log)
```

### Security Configuration

```yaml
security:
  jwt:
    secret: string              # JWT signing secret (required)
    access_expiry: int          # Access token expiry in seconds (default: 900 = 15min)
    refresh_expiry: int         # Refresh token expiry in seconds (default: 604800 = 7 days)
    algorithm: string           # JWT algorithm: HS256|HS384|HS512 (default: HS256)
    issuer: string              # JWT issuer (default: d3-mail)

  password:
    algorithm: string          # Hashing algorithm: argon2|bcrypt (default: argon2)
    min_length: int            # Minimum password length (default: 8)
    require_upper: bool        # Require uppercase letters (default: true)
    require_lower: bool        # Require lowercase letters (default: true)
    require_number: bool       # Require numbers (default: true)
    require_special: bool      # Require special characters (default: false)
    iterations: int            # Argon2 iterations (default: 3)
    memory: int                # Argon2 memory in KB (default: 65536)
    parallelism: int           # Argon2 parallelism (default: 4)

  cors:
    enabled: bool              # Enable CORS (default: true)
    allow_origins: []string   # Allowed origins
    allow_methods: []string   # Allowed HTTP methods
    allow_headers: []string   # Allowed headers
    allow_credentials: bool   # Allow credentials (default: true)
    max_age: int              # Preflight cache duration (default: 86400)

  csrf:
    enabled: bool             # Enable CSRF protection (default: true)
    cookie_name: string       # CSRF cookie name (default: d3-csrf)
    cookie_secure: bool       # Secure cookie flag (default: true)
    cookie_http_only: bool    # HTTP-only cookie flag (default: true)
    header_name: string       # CSRF header name (default: X-CSRF-Token)
```

### Rate Limiting Configuration

```yaml
rate_limit:
  enabled: bool               # Enable rate limiting (default: true)
  requests_per_min: int       # Global requests per minute (default: 60)
  burst: int                 # Burst allowance (default: 10)
  by_ip: bool                # Rate limit by IP (default: true)
  by_api_key: bool           # Rate limit by API key (default: true)
  whitelist: []string       # IP whitelist
  endpoints:                 # Per-endpoint rate limits
    /api/v1/auth/login:
      requests_per_min: 10
      burst: 5
```

### Feature Flags

```yaml
features:
  marketing_module: true       # Enable marketing module
  transactional_module: true   # Enable transactional email module
  domain_management: true     # Enable domain management
  api_access: true            # Enable API key access
  two_factor_auth: false      # Enable 2FA
  sso: false                  # Enable SSO (future)
  webhooks: true              # Enable webhooks
  analytics: true             # Enable analytics
  open_tracking: true         # Enable open tracking
  click_tracking: true       # Enable click tracking
  dkim_signing: true          # Enable DKIM signing
  warmup_mode: false         # Enable IP warmup mode
```

### Theme Configuration

```yaml
themes:
  current: string                    # Current theme (default: default)
  variables:                         # CSS custom properties
    color-primary: "#3b82f6"
    color-secondary: "#6366f1"
    color-success: "#22c55e"
    color-warning: "#f59e0b"
    color-error: "#ef4444"
    color-background: "#ffffff"
    color-surface: "#f9fafb"
    color-text: "#111827"
    color-text-muted: "#6b7280"
    color-border: "#e5e7eb"
    font-family: "system-ui, -apple-system, sans-serif"
    font-size-base: "16px"
    border-radius: "6px"
    spacing-unit: "4px"
  paths:                             # Theme file paths
    - ./static/css/themes
```

## Example Configuration

```yaml
service:
  name: d3-mail
  host: 0.0.0.0
  port: 8080
  version: 1.0.0
  environment: production

database:
  type: libsql
  path: /var/lib/d3-mail/data.db
  max_conns: 20
  min_conns: 5

log:
  level: info
  format: json
  output: stdout

security:
  jwt:
    secret: ${D3_JWT_SECRET}
    access_expiry: 900
    refresh_expiry: 604800
  password:
    algorithm: argon2
    min_length: 12
  cors:
    enabled: true
    allow_origins:
      - https://mail.example.com

rate_limit:
  enabled: true
  requests_per_min: 100

features:
  marketing_module: true
  transactional_module: true
  domain_management: true
  open_tracking: true
  click_tracking: true
  dkim_signing: true
```
