// Package models contains all shared entity definitions for D3-Mail
package models

import (
	"time"
)

type User struct {
	ID               string     `json:"id" db:"id"`
	Email            string     `json:"email" db:"email"`
	PasswordHash     string     `json:"-" db:"password_hash"`
	FirstName        string     `json:"first_name" db:"first_name"`
	LastName         string     `json:"last_name" db:"last_name"`
	Role             string     `json:"role" db:"role"`
	TenantID         string     `json:"tenant_id" db:"tenant_id"`
	IsActive         bool       `json:"is_active" db:"is_active"`
	IsSuperAdmin     bool       `json:"is_super_admin" db:"is_super_admin"`
	TwoFactorEnabled bool       `json:"two_factor_enabled" db:"two_factor_enabled"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
	LastLoginAt      *time.Time `json:"last_login_at" db:"last_login_at"`
}

type Role string

const (
	RoleSuperAdmin  Role = "super_admin"
	RoleClientAdmin Role = "client_admin"
	RoleEditor      Role = "editor"
	RoleAPIUser     Role = "api_user"
	RoleViewer      Role = "viewer"
)

func (r Role) String() string {
	return string(r)
}

func (r Role) IsValid() bool {
	switch r {
	case RoleSuperAdmin, RoleClientAdmin, RoleEditor, RoleAPIUser, RoleViewer:
		return true
	}
	return false
}

func (r Role) Permissions() []string {
	switch r {
	case RoleSuperAdmin:
		return []string{"*"}
	case RoleClientAdmin:
		return []string{"users:read", "users:write", "domains:read", "domains:write", "emails:send", "campaigns:read", "campaigns:write", "templates:read", "templates:write", "settings:read", "settings:write"}
	case RoleEditor:
		return []string{"templates:read", "templates:write", "campaigns:read", "campaigns:write", "emails:send"}
	case RoleAPIUser:
		return []string{"emails:send", "templates:read"}
	case RoleViewer:
		return []string{"users:read", "domains:read", "campaigns:read", "templates:read"}
	default:
		return []string{}
	}
}

type RefreshToken struct {
	ID        string     `json:"id" db:"id"`
	UserID    string     `json:"user_id" db:"user_id"`
	Token     string     `json:"token" db:"token"`
	ExpiresAt time.Time  `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	RevokedAt *time.Time `json:"revoked_at" db:"revoked_at"`
}

type APIKey struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Key         string     `json:"key" db:"key"`
	UserID      string     `json:"user_id" db:"user_id"`
	TenantID    string     `json:"tenant_id" db:"tenant_id"`
	Permissions []string   `json:"permissions" db:"permissions"`
	RateLimit   int        `json:"rate_limit" db:"rate_limit"`
	LastUsedAt  *time.Time `json:"last_used_at" db:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at" db:"expires_at"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type Domain struct {
	ID             string    `json:"id" db:"id"`
	Name           string    `json:"name" db:"name"`
	TenantID       string    `json:"tenant_id" db:"tenant_id"`
	Type           string    `json:"type" db:"type"`
	SPFStatus      string    `json:"spf_status" db:"spf_status"`
	DKIMStatus     string    `json:"dkim_status" db:"dkim_status"`
	DMARCStatus    string    `json:"dmarc_status" db:"dmarc_status"`
	DKIMSelector   string    `json:"dkim_selector" db:"dkim_selector"`
	DKIMPublicKey  string    `json:"dkim_public_key" db:"dkim_public_key"`
	DKIMPrivateKey string    `json:"-" db:"dkim_private_key"`
	RateLimit      int       `json:"rate_limit" db:"rate_limit"`
	IsVerified     bool      `json:"is_verified" db:"is_verified"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

const (
	DomainTypeTransactional = "transactional"
	DomainTypeMarketing     = "marketing"
)

const (
	DomainStatusPending  = "pending"
	DomainStatusVerified = "verified"
	DomainStatusFailed   = "failed"
)

type Email struct {
	ID        string     `json:"id" db:"id"`
	TenantID  string     `json:"tenant_id" db:"tenant_id"`
	DomainID  string     `json:"domain_id" db:"domain_id"`
	From      string     `json:"from" db:"from"`
	FromName  string     `json:"from_name" db:"from_name"`
	To        string     `json:"to" db:"to"`
	CC        string     `json:"cc" db:"cc"`
	BCC       string     `json:"bcc" db:"bcc"`
	ReplyTo   string     `json:"reply_to" db:"reply_to"`
	Subject   string     `json:"subject" db:"subject"`
	BodyHTML  string     `json:"body_html" db:"body_html"`
	BodyText  string     `json:"body_text" db:"body_text"`
	Headers   string     `json:"headers" db:"headers"`
	Status    string     `json:"status" db:"status"`
	ErrorMsg  string     `json:"error_msg" db:"error_msg"`
	SentAt    *time.Time `json:"sent_at" db:"sent_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

const (
	EmailStatusQueued   = "queued"
	EmailStatusSending  = "sending"
	EmailStatusSent     = "sent"
	EmailStatusFailed   = "failed"
	EmailStatusBounced  = "bounced"
	EmailStatusRejected = "rejected"
)

type Template struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Subject   string    `json:"subject" db:"subject"`
	BodyHTML  string    `json:"body_html" db:"body_html"`
	BodyText  string    `json:"body_text" db:"body_text"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Version   int       `json:"version" db:"version"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Subscriber struct {
	ID           string     `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	TenantID     string     `json:"tenant_id" db:"tenant_id"`
	Status       string     `json:"status" db:"status"`
	FirstName    string     `json:"first_name" db:"first_name"`
	LastName     string     `json:"last_name" db:"last_name"`
	Attributes   string     `json:"attributes" db:"attributes"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	LastActiveAt *time.Time `json:"last_active_at" db:"last_active_at"`
}

const (
	SubscriberStatusActive       = "active"
	SubscriberStatusUnsubscribed = "unsubscribed"
	SubscriberStatusBounced      = "bounced"
	SubscriberStatusComplained   = "complained"
	SubscriberStatusPending      = "pending"
)

type List struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	IsPublic    bool      `json:"is_public" db:"is_public"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ListSubscriber struct {
	ListID       string    `json:"list_id" db:"list_id"`
	SubscriberID string    `json:"subscriber_id" db:"subscriber_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Tag struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	TenantID string `json:"tenant_id" db:"tenant_id"`
	Color    string `json:"color" db:"color"`
}

type Campaign struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Subject     string     `json:"subject" db:"subject"`
	FromEmail   string     `json:"from_email" db:"from_email"`
	FromName    string     `json:"from_name" db:"from_name"`
	ReplyTo     string     `json:"reply_to" db:"reply_to"`
	TenantID    string     `json:"tenant_id" db:"tenant_id"`
	ListID      string     `json:"list_id" db:"list_id"`
	TemplateID  string     `json:"template_id" db:"template_id"`
	Content     string     `json:"content" db:"content"`
	Status      string     `json:"status" db:"status"`
	ScheduledAt *time.Time `json:"scheduled_at" db:"scheduled_at"`
	SentAt      *time.Time `json:"sent_at" db:"sent_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

const (
	CampaignStatusDraft     = "draft"
	CampaignStatusScheduled = "scheduled"
	CampaignStatusSending   = "sending"
	CampaignStatusSent      = "sent"
	CampaignStatusPaused    = "paused"
	CampaignStatusCancelled = "cancelled"
)

type CampaignRecipient struct {
	CampaignID   string     `json:"campaign_id" db:"campaign_id"`
	SubscriberID string     `json:"subscriber_id" db:"subscriber_id"`
	Email        string     `json:"email" db:"email"`
	Status       string     `json:"status" db:"status"`
	SentAt       *time.Time `json:"sent_at" db:"sent_at"`
	OpenedAt     *time.Time `json:"opened_at" db:"opened_at"`
	ClickedAt    *time.Time `json:"clicked_at" db:"clicked_at"`
	BouncedAt    *time.Time `json:"bounced_at" db:"bounced_at"`
}

const (
	RecipientStatusPending = "pending"
	RecipientStatusSent    = "sent"
	RecipientStatusOpened  = "opened"
	RecipientStatusClicked = "clicked"
	RecipientStatusBounced = "bounced"
	RecipientStatusFailed  = "failed"
)

type Webhook struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	URL       string    `json:"url" db:"url"`
	Events    []string  `json:"events" db:"events"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	Secret    string    `json:"-" db:"secret"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Event struct {
	ID        string    `json:"id" db:"id"`
	Type      string    `json:"type" db:"type"`
	Source    string    `json:"source" db:"source"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	Data      string    `json:"data" db:"data"`
	Processed bool      `json:"processed" db:"processed"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

const (
	EventTypeUserRegistered   = "user.registered"
	EventTypeUserActivated    = "user.activated"
	EventTypeUserDeactivated  = "user.deactivated"
	EventTypePasswordReset    = "user.password_reset"
	EventTypeEmailOpened      = "email.opened"
	EventTypeEmailClicked     = "email.clicked"
	EventTypeEmailBounced     = "email.bounced"
	EventTypeEmailComplained  = "email.complained"
	EventTypeEmailSent        = "email.sent"
	EventTypeCampaignSent     = "campaign.sent"
	EventTypeSubscriberJoined = "subscriber.joined"
	EventTypeSubscriberLeft   = "subscriber.left"
)

type Job struct {
	ID          string     `json:"id" db:"id"`
	Type        string     `json:"type" db:"type"`
	Payload     string     `json:"payload" db:"payload"`
	Status      string     `json:"status" db:"status"`
	Attempts    int        `json:"attempts" db:"attempts"`
	MaxAttempts int        `json:"max_attempts" db:"max_attempts"`
	ErrorMsg    string     `json:"error_msg" db:"error_msg"`
	ScheduledAt time.Time  `json:"scheduled_at" db:"scheduled_at"`
	StartedAt   *time.Time `json:"started_at" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

const (
	JobStatusPending   = "pending"
	JobStatusRunning   = "running"
	JobStatusCompleted = "completed"
	JobStatusFailed    = "failed"
	JobStatusDead      = "dead"
)

const (
	JobTypeSendEmail       = "send_email"
	JobTypeProcessCampaign = "process_campaign"
	JobTypeVerifyDomain    = "verify_domain"
	JobTypeProcessWebhook  = "process_webhook"
	JobTypeWarmupIP        = "warmup_ip"
)

type Suppression struct {
	ID        string    `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	Reason    string    `json:"reason" db:"reason"`
	Source    string    `json:"source" db:"source"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

const (
	SuppressionReasonBounced      = "bounced"
	SuppressionReasonComplained   = "complained"
	SuppressionReasonUnsubscribed = "unsubscribed"
	SuppressionReasonManual       = "manual"
)
