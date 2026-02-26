package transport

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("transport not implemented")

type Email struct {
	From     string
	FromName string
	To       string
	CC       string
	BCC      string
	ReplyTo  string
	Subject  string
	HTMLBody string
	TextBody string
	Headers  map[string]string
}

type Result struct {
	MessageID string
	Status    string
	Error     error
}

type MailTransport interface {
	Send(ctx context.Context, email Email) (Result, error)
	SendBatch(ctx context.Context, emails []Email) ([]Result, error)
	Connect(ctx context.Context) error
	Disconnect(ctx context.Context) error
	HealthCheck(ctx context.Context) error
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	UseTLS   bool
	FromName string
}

func NewSMTPTransport(config SMTPConfig) MailTransport {
	return &SMTPTransport{config: config}
}

type SMTPTransport struct {
	config SMTPConfig
}

func (t *SMTPTransport) Send(ctx context.Context, email Email) (Result, error) {
	return Result{}, ErrNotImplemented
}

func (t *SMTPTransport) SendBatch(ctx context.Context, emails []Email) ([]Result, error) {
	return nil, ErrNotImplemented
}

func (t *SMTPTransport) Connect(ctx context.Context) error {
	return nil
}

func (t *SMTPTransport) Disconnect(ctx context.Context) error {
	return nil
}

func (t *SMTPTransport) HealthCheck(ctx context.Context) error {
	return nil
}

type MockTransport struct{}

func NewMockTransport() MailTransport {
	return &MockTransport{}
}

func (t *MockTransport) Send(ctx context.Context, email Email) (Result, error) {
	return Result{
		MessageID: "mock-" + email.To,
		Status:    "sent",
	}, nil
}

func (t *MockTransport) SendBatch(ctx context.Context, emails []Email) ([]Result, error) {
	results := make([]Result, len(emails))
	for i, email := range emails {
		results[i] = Result{
			MessageID: "mock-" + email.To,
			Status:    "sent",
		}
	}
	return results, nil
}

func (t *MockTransport) Connect(ctx context.Context) error {
	return nil
}

func (t *MockTransport) Disconnect(ctx context.Context) error {
	return nil
}

func (t *MockTransport) HealthCheck(ctx context.Context) error {
	return nil
}
