package config

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type FeatureFlagRegistry struct {
	flags map[string]bool
	mu    sync.RWMutex
}

var (
	flagRegistry     *FeatureFlagRegistry
	flagRegistryOnce sync.Once
)

func GetFeatureFlags() *FeatureFlagRegistry {
	flagRegistryOnce.Do(func() {
		flagRegistry = &FeatureFlagRegistry{
			flags: make(map[string]bool),
		}
		cfg := Get()
		flagRegistry.flags["marketing_module"] = cfg.Features.MarketingModule
		flagRegistry.flags["transactional_module"] = cfg.Features.TransactionalModule
		flagRegistry.flags["domain_management"] = cfg.Features.DomainManagement
		flagRegistry.flags["api_access"] = cfg.Features.APIAccess
		flagRegistry.flags["two_factor_auth"] = cfg.Features.TwoFactorAuth
		flagRegistry.flags["sso"] = cfg.Features.SSO
		flagRegistry.flags["webhooks"] = cfg.Features.Webhooks
		flagRegistry.flags["analytics"] = cfg.Features.Analytics
		flagRegistry.flags["open_tracking"] = cfg.Features.OpenTracking
		flagRegistry.flags["click_tracking"] = cfg.Features.ClickTracking
		flagRegistry.flags["dkim_signing"] = cfg.Features.DKIMSigning
		flagRegistry.flags["warmup_mode"] = cfg.Features.WarmupMode
	})
	return flagRegistry
}

func (r *FeatureFlagRegistry) IsEnabled(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.flags[name]
}

func (r *FeatureFlagRegistry) Enable(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flags[name] = true
}

func (r *FeatureFlagRegistry) Disable(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flags[name] = false
}

func (r *FeatureFlagRegistry) GetAll() map[string]bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	Copy := make(map[string]bool, len(r.flags))
	for k, v := range r.flags {
		Copy[k] = v
	}
	return Copy
}

func (r *FeatureFlagRegistry) ReloadFromEnv() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v := os.Getenv("D3_FEATURE_MARKETING"); v != "" {
		r.flags["marketing_module"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_TRANSACTIONAL"); v != "" {
		r.flags["transactional_module"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_DOMAIN"); v != "" {
		r.flags["domain_management"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_API"); v != "" {
		r.flags["api_access"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_2FA"); v != "" {
		r.flags["two_factor_auth"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_WEBHOOKS"); v != "" {
		r.flags["webhooks"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_ANALYTICS"); v != "" {
		r.flags["analytics"] = v == "true"
	}
	if v := os.Getenv("D3_FEATURE_WARMUP"); v != "" {
		r.flags["warmup_mode"] = v == "true"
	}
}

type ThemeVariables struct {
	variables map[string]string
	mu        sync.RWMutex
}

var (
	themeVars     *ThemeVariables
	themeVarsOnce sync.Once
)

func GetThemeVariables() *ThemeVariables {
	themeVarsOnce.Do(func() {
		themeVars = &ThemeVariables{
			variables: make(map[string]string),
		}
		cfg := Get()
		for k, v := range cfg.Themes.Variables {
			themeVars.variables[k] = v
		}
	})
	return themeVars
}

func (t *ThemeVariables) Get(name string) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.variables[name]
}

func (t *ThemeVariables) GetAll() map[string]string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	copy := make(map[string]string, len(t.variables))
	for k, v := range t.variables {
		copy[k] = v
	}
	return copy
}

func (t *ThemeVariables) Set(name, value string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.variables[name] = value
}

func (t *ThemeVariables) SetMultiple(vars map[string]string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, v := range vars {
		t.variables[k] = v
	}
}

func (t *ThemeVariables) GenerateCSS() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	css := ":root {\n"
	for k, v := range t.variables {
		css += fmt.Sprintf("  --%s: %s;\n", k, v)
	}
	css += "}\n"
	return css
}

func (t *ThemeVariables) Reload() {
	t.mu.Lock()
	defer t.mu.Unlock()
	cfg := Get()
	t.variables = make(map[string]string)
	for k, v := range cfg.Themes.Variables {
		t.variables[k] = v
	}
}

type ConfigReloader struct {
	interval time.Duration
	stopCh   chan struct{}
	running  bool
	mu       sync.Mutex
}

var globalReloader *ConfigReloader

func GetConfigReloader() *ConfigReloader {
	if globalReloader == nil {
		globalReloader = &ConfigReloader{
			interval: 30 * time.Second,
			stopCh:   make(chan struct{}),
		}
	}
	return globalReloader
}

func (r *ConfigReloader) Start(onReload func(*Config)) {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cfg := Get()
				if onReload != nil {
					onReload(cfg)
				}
			case <-r.stopCh:
				return
			}
		}
	}()
}

func (r *ConfigReloader) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		close(r.stopCh)
		r.stopCh = make(chan struct{})
		r.running = false
	}
}

func (r *ConfigReloader) SetInterval(d time.Duration) {
	r.interval = d
}
