package pool

import (
	"context"
	"sync"
	"time"

	"d3-mail/services/smtp-service/internal/transport"
)

type ConnectionPool struct {
	mu         sync.RWMutex
	transports map[string]transport.MailTransport
	configs    map[string]SMTPConfig
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	UseTLS   bool
	FromName string
	MaxConns int
}

func NewConnectionPool() *ConnectionPool {
	return &ConnectionPool{
		transports: make(map[string]transport.MailTransport),
		configs:    make(map[string]SMTPConfig),
	}
}

func (p *ConnectionPool) Register(id string, config SMTPConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.configs[id] = config
	p.transports[id] = transport.NewSMTPTransport(transport.SMTPConfig{
		Host:     config.Host,
		Port:     config.Port,
		Username: config.Username,
		Password: config.Password,
		UseTLS:   config.UseTLS,
		FromName: config.FromName,
	})
}

func (p *ConnectionPool) Get(id string) transport.MailTransport {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.transports[id]
}

func (p *ConnectionPool) Remove(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.transports, id)
	delete(p.configs, id)
}

func (p *ConnectionPool) HealthCheckAll(ctx context.Context) map[string]error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	results := make(map[string]error)
	for id, t := range p.transports {
		if err := t.HealthCheck(ctx); err != nil {
			results[id] = err
		}
	}
	return results
}

func (p *ConnectionPool) ConnectAll(ctx context.Context) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, t := range p.transports {
		if err := t.Connect(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (p *ConnectionPool) DisconnectAll(ctx context.Context) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for _, t := range p.transports {
		t.Disconnect(ctx)
	}
}

func (p *ConnectionPool) StartHealthChecker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				p.HealthCheckAll(ctx)
			}
		}
	}()
}
