package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/dot-three-dev/mail/shared/database"
	"github.com/dot-three-dev/mail/shared/models"
)

type UserRepository struct {
	db database.Database
}

func NewUserRepository(db database.Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, first_name, last_name, role, tenant_id, is_active, is_super_admin, two_factor_enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.Role, user.TenantID, user.IsActive, user.IsSuperAdmin, user.TwoFactorEnabled,
		user.CreatedAt.Format(time.RFC3339), user.UpdatedAt.Format(time.RFC3339),
	)
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT * FROM users WHERE id = ?`
	row := r.db.QueryRow(ctx, query, id)
	return r.scanUser(row)
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT * FROM users WHERE email = ?`
	row := r.db.QueryRow(ctx, query, email)
	return r.scanUser(row)
}

func (r *UserRepository) GetByPasswordResetToken(ctx context.Context, token string) (*models.User, error) {
	query := `SELECT * FROM users WHERE password_reset_token = ? AND password_reset_expires > ?`
	row := r.db.QueryRow(ctx, query, token, time.Now().UTC().Format(time.RFC3339))
	return r.scanUser(row)
}

func (r *UserRepository) Update(ctx context.Context, id, firstName, lastName string) (*models.User, error) {
	query := `UPDATE users SET first_name = ?, last_name = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, firstName, lastName, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	query := `UPDATE users SET password_hash = ?, updated_at = ?, password_reset_token = NULL, password_reset_expires = NULL WHERE id = ?`
	_, err := r.db.Exec(ctx, query, passwordHash, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id string, at time.Time) error {
	query := `UPDATE users SET last_login_at = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, at.Format(time.RFC3339), id)
	return err
}

func (r *UserRepository) SetPasswordResetToken(ctx context.Context, id, token string, expiresAt time.Time) error {
	query := `UPDATE users SET password_reset_token = ?, password_reset_expires = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, token, expiresAt.Format(time.RFC3339), id)
	return err
}

func (r *UserRepository) Enable2FA(ctx context.Context, id, secret string) error {
	query := `UPDATE users SET two_factor_enabled = 1, two_factor_secret = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, secret, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

func (r *UserRepository) Disable2FA(ctx context.Context, id string) error {
	query := `UPDATE users SET two_factor_enabled = 0, two_factor_secret = NULL, updated_at = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

func (r *UserRepository) MarkEmailVerified(ctx context.Context, token string) error {
	query := `UPDATE users SET email_verified = 1, email_verify_token = NULL, updated_at = ? WHERE email_verify_token = ?`
	_, err := r.db.Exec(ctx, query, time.Now().UTC().Format(time.RFC3339), token)
	return err
}

func (r *UserRepository) scanUser(row database.Row) (*models.User, error) {
	var u models.User
	var createdAt, updatedAt, lastLoginAt, twoFactorSecret, passwordResetToken, passwordResetExpires, emailVerifyToken string

	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &u.TenantID, &u.IsActive, &u.IsSuperAdmin, &u.TwoFactorEnabled,
		&createdAt, &updatedAt, &lastLoginAt, &twoFactorSecret, &passwordResetToken, &passwordResetExpires, &emailVerifyToken,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	if lastLoginAt != "" {
		u.LastLoginAt, _ = func() (*time.Time, error) {
			t, _ := time.Parse(time.RFC3339, lastLoginAt)
			return &t, nil
		}()
	}

	return &u, nil
}

type RefreshTokenRepository struct {
	db database.Database
}

func NewRefreshTokenRepository(db database.Database) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	var revokedAt *string
	if token.RevokedAt != nil {
		s := token.RevokedAt.Format(time.RFC3339)
		revokedAt = &s
	}
	_, err := r.db.Exec(ctx, query,
		token.ID, token.UserID, token.Token,
		token.ExpiresAt.Format(time.RFC3339), token.CreatedAt.Format(time.RFC3339),
		revokedAt,
	)
	return err
}

func (r *RefreshTokenRepository) GetByToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	query := `SELECT * FROM refresh_tokens WHERE token = ?`
	row := r.db.QueryRow(ctx, query, token)
	return r.scanToken(row)
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, token string) error {
	query := `UPDATE refresh_tokens SET revoked_at = ? WHERE token = ?`
	_, err := r.db.Exec(ctx, query, time.Now().UTC().Format(time.RFC3339), token)
	return err
}

func (r *RefreshTokenRepository) RevokeByToken(ctx context.Context, token string) error {
	return r.Revoke(ctx, token)
}

func (r *RefreshTokenRepository) scanToken(row database.Row) (*models.RefreshToken, error) {
	var t models.RefreshToken
	var createdAt, expiresAt, revokedAt string

	err := row.Scan(&t.ID, &t.UserID, &t.Token, &expiresAt, &createdAt, &revokedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	t.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	t.ExpiresAt, _ = time.Parse(time.RFC3339, expiresAt)
	if revokedAt != "" {
		t.RevokedAt, _ = func() (*time.Time, error) {
			t, _ := time.Parse(time.RFC3339, revokedAt)
			return &t, nil
		}()
	}

	return &t, nil
}

type APIKeyRepository struct {
	db database.Database
}

func NewAPIKeyRepository(db database.Database) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

func (r *APIKeyRepository) Create(ctx context.Context, key *models.APIKey) error {
	query := `
		INSERT INTO api_keys (id, name, key, user_id, tenant_id, permissions, rate_limit, last_used_at, expires_at, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	permissions := "" // permissions stored as JSON
	var lastUsedAt *string
	var expiresAt *string
	if key.ExpiresAt != nil {
		s := key.ExpiresAt.Format(time.RFC3339)
		expiresAt = &s
	}
	_, err := r.db.Exec(ctx, query,
		key.ID, key.Name, key.Key, key.UserID, key.TenantID,
		permissions,
		key.RateLimit, lastUsedAt,
		expiresAt,
		key.IsActive, key.CreatedAt.Format(time.RFC3339),
	)
	return err
}

func (r *APIKeyRepository) GetByKey(ctx context.Context, key string) (*models.APIKey, error) {
	query := `SELECT * FROM api_keys WHERE key = ? AND is_active = 1`
	row := r.db.QueryRow(ctx, query, key)
	return r.scanKey(row)
}

func (r *APIKeyRepository) GetByUserID(ctx context.Context, userID string) ([]*models.APIKey, error) {
	query := `SELECT * FROM api_keys WHERE user_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*models.APIKey
	for rows.Next() {
		key, err := r.scanKeyRow(rows)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}

func (r *APIKeyRepository) Revoke(ctx context.Context, keyID, userID string) error {
	query := `UPDATE api_keys SET is_active = 0 WHERE id = ? AND user_id = ?`
	_, err := r.db.Exec(ctx, query, keyID, userID)
	return err
}

func (r *APIKeyRepository) UpdateLastUsed(ctx context.Context, keyID string) error {
	query := `UPDATE api_keys SET last_used_at = ? WHERE id = ?`
	_, err := r.db.Exec(ctx, query, time.Now().UTC().Format(time.RFC3339), keyID)
	return err
}

func (r *APIKeyRepository) scanKey(row database.Row) (*models.APIKey, error) {
	var k models.APIKey
	var createdAt, lastUsedAt, expiresAt string

	err := row.Scan(
		&k.ID, &k.Name, &k.Key, &k.UserID, &k.TenantID, &k.Permissions,
		&k.RateLimit, &lastUsedAt, &expiresAt, &k.IsActive, &createdAt,
	)
	if err != nil {
		return nil, err
	}

	k.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if lastUsedAt != "" {
		t, _ := time.Parse(time.RFC3339, lastUsedAt)
		k.LastUsedAt = &t
	}
	if expiresAt != "" {
		t, _ := time.Parse(time.RFC3339, expiresAt)
		k.ExpiresAt = &t
	}

	return &k, nil
}

func (r *APIKeyRepository) scanKeyRow(rows database.Rows) (*models.APIKey, error) {
	var k models.APIKey
	var createdAt, lastUsedAt, expiresAt string

	err := rows.Scan(
		&k.ID, &k.Name, &k.Key, &k.UserID, &k.TenantID, &k.Permissions,
		&k.RateLimit, &lastUsedAt, &expiresAt, &k.IsActive, &createdAt,
	)
	if err != nil {
		return nil, err
	}

	k.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if lastUsedAt != "" {
		k.LastUsedAt, _ = func() (*time.Time, error) {
			t, _ := time.Parse(time.RFC3339, lastUsedAt)
			return &t, nil
		}()
	}
	if expiresAt != "" {
		t, _ := time.Parse(time.RFC3339, expiresAt)
		k.ExpiresAt = &t
	}

	return &k, nil
}
