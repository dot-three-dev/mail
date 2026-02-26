// Package migrations provides database migration utilities
package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/dot-three-dev/mail/shared/database"
)

type Migration struct {
	ID   string
	Up   func(ctx context.Context, db database.Database) error
	Down func(ctx context.Context, db database.Database) error
}

type MigrationManager struct {
	db         database.Database
	migrations []Migration
	tableName  string
}

func NewManager(db database.Database) *MigrationManager {
	return &MigrationManager{
		db:         db,
		migrations: []Migration{},
		tableName:  "schema_migrations",
	}
}

func (m *MigrationManager) Register(migration Migration) {
	m.migrations = append(m.migrations, migration)
}

func (m *MigrationManager) Up(ctx context.Context) error {
	if err := m.ensureMigrationsTable(ctx); err != nil {
		return err
	}

	for _, migration := range m.migrations {
		applied, err := m.isMigrationApplied(ctx, migration.ID)
		if err != nil {
			return err
		}

		if applied {
			continue
		}

		if err := migration.Up(ctx, m.db); err != nil {
			return fmt.Errorf("migration %s failed: %w", migration.ID, err)
		}

		if err := m.recordMigration(ctx, migration.ID); err != nil {
			return err
		}

		fmt.Printf("Applied migration: %s\n", migration.ID)
	}

	return nil
}

func (m *MigrationManager) Down(ctx context.Context) error {
	if err := m.ensureMigrationsTable(ctx); err != nil {
		return err
	}

	for i := len(m.migrations) - 1; i >= 0; i-- {
		migration := m.migrations[i]

		applied, err := m.isMigrationApplied(ctx, migration.ID)
		if err != nil {
			return err
		}

		if !applied {
			continue
		}

		if err := migration.Down(ctx, m.db); err != nil {
			return fmt.Errorf("migration %s rollback failed: %w", migration.ID, err)
		}

		if err := m.removeMigration(ctx, migration.ID); err != nil {
			return err
		}

		fmt.Printf("Rolled back migration: %s\n", migration.ID)
	}

	return nil
}

func (m *MigrationManager) ensureMigrationsTable(ctx context.Context) error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL
		)
	`, m.tableName)

	_, err := m.db.Exec(ctx, query)
	return err
}

func (m *MigrationManager) isMigrationApplied(ctx context.Context, id string) (bool, error) {
	query := fmt.Sprintf("SELECT 1 FROM %s WHERE id = ?", m.tableName)
	row := m.db.QueryRow(ctx, query, id)

	var exists int
	err := row.Scan(&exists)
	if err == nil {
		return true, nil
	}

	return false, nil
}

func (m *MigrationManager) recordMigration(ctx context.Context, id string) error {
	query := fmt.Sprintf("INSERT INTO %s (id, applied_at) VALUES (?, ?)", m.tableName)
	_, err := m.db.Exec(ctx, query, id, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (m *MigrationManager) removeMigration(ctx context.Context, id string) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", m.tableName)
	_, err := m.db.Exec(ctx, query, id)
	return err
}

var CoreMigrations = []Migration{
	{
		ID: "001_create_users",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS users (
					id TEXT PRIMARY KEY,
					email TEXT UNIQUE NOT NULL,
					password_hash TEXT NOT NULL,
					first_name TEXT,
					last_name TEXT,
					role TEXT NOT NULL DEFAULT 'viewer',
					tenant_id TEXT,
					is_active INTEGER NOT NULL DEFAULT 1,
					is_super_admin INTEGER NOT NULL DEFAULT 0,
					two_factor_enabled INTEGER NOT NULL DEFAULT 0,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL,
					last_login_at TEXT
				);
				CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
				CREATE INDEX IF NOT EXISTS idx_users_tenant ON users(tenant_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS users")
			return err
		},
	},
	{
		ID: "002_create_refresh_tokens",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS refresh_tokens (
					id TEXT PRIMARY KEY,
					user_id TEXT NOT NULL,
					token TEXT UNIQUE NOT NULL,
					expires_at TEXT NOT NULL,
					created_at TEXT NOT NULL,
					revoked_at TEXT,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_tokens_user ON refresh_tokens(user_id);
				CREATE INDEX IF NOT EXISTS idx_tokens_token ON refresh_tokens(token);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS refresh_tokens")
			return err
		},
	},
	{
		ID: "003_create_api_keys",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS api_keys (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					key TEXT UNIQUE NOT NULL,
					user_id TEXT NOT NULL,
					tenant_id TEXT,
					permissions TEXT,
					rate_limit INTEGER NOT NULL DEFAULT 1000,
					last_used_at TEXT,
					expires_at TEXT,
					is_active INTEGER NOT NULL DEFAULT 1,
					created_at TEXT NOT NULL,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_api_keys_key ON api_keys(key);
				CREATE INDEX IF NOT EXISTS idx_api_keys_user ON api_keys(user_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS api_keys")
			return err
		},
	},
	{
		ID: "004_create_domains",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS domains (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					tenant_id TEXT,
					type TEXT NOT NULL DEFAULT 'transactional',
					spf_status TEXT NOT NULL DEFAULT 'pending',
					dkim_status TEXT NOT NULL DEFAULT 'pending',
					dmarc_status TEXT NOT NULL DEFAULT 'pending',
					dkim_selector TEXT,
					dkim_public_key TEXT,
					dkim_private_key TEXT,
					rate_limit INTEGER NOT NULL DEFAULT 100,
					is_verified INTEGER NOT NULL DEFAULT 0,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_domains_name ON domains(name);
				CREATE INDEX IF NOT EXISTS idx_domains_tenant ON domains(tenant_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS domains")
			return err
		},
	},
	{
		ID: "005_create_templates",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS templates (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					subject TEXT,
					body_html TEXT,
					body_text TEXT,
					tenant_id TEXT,
					event_type TEXT,
					version INTEGER NOT NULL DEFAULT 1,
					is_active INTEGER NOT NULL DEFAULT 1,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_templates_name ON templates(name);
				CREATE INDEX IF NOT EXISTS idx_templates_tenant ON templates(tenant_id);
				CREATE INDEX IF NOT EXISTS idx_templates_event ON templates(event_type);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS templates")
			return err
		},
	},
	{
		ID: "006_create_jobs",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS jobs (
					id TEXT PRIMARY KEY,
					type TEXT NOT NULL,
					payload TEXT,
					status TEXT NOT NULL DEFAULT 'pending',
					attempts INTEGER NOT NULL DEFAULT 0,
					max_attempts INTEGER NOT NULL DEFAULT 5,
					error_msg TEXT,
					scheduled_at TEXT NOT NULL,
					started_at TEXT,
					completed_at TEXT,
					created_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
				CREATE INDEX IF NOT EXISTS idx_jobs_type ON jobs(type);
				CREATE INDEX IF NOT EXISTS idx_jobs_scheduled ON jobs(scheduled_at);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS jobs")
			return err
		},
	},
	{
		ID: "007_create_subscribers",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS subscribers (
					id TEXT PRIMARY KEY,
					email TEXT NOT NULL,
					tenant_id TEXT,
					status TEXT NOT NULL DEFAULT 'active',
					first_name TEXT,
					last_name TEXT,
					attributes TEXT,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL,
					last_active_at TEXT
				);
				CREATE INDEX IF NOT EXISTS idx_subscribers_email ON subscribers(email);
				CREATE INDEX IF NOT EXISTS idx_subscribers_tenant ON subscribers(tenant_id);
				CREATE INDEX IF NOT EXISTS idx_subscribers_status ON subscribers(status);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS subscribers")
			return err
		},
	},
	{
		ID: "008_create_lists",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS lists (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					description TEXT,
					tenant_id TEXT,
					is_public INTEGER NOT NULL DEFAULT 0,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_lists_tenant ON lists(tenant_id);

				CREATE TABLE IF NOT EXISTS list_subscribers (
					list_id TEXT NOT NULL,
					subscriber_id TEXT NOT NULL,
					created_at TEXT NOT NULL,
					PRIMARY KEY (list_id, subscriber_id),
					FOREIGN KEY (list_id) REFERENCES lists(id) ON DELETE CASCADE,
					FOREIGN KEY (subscriber_id) REFERENCES subscribers(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_list_subs_list ON list_subscribers(list_id);
				CREATE INDEX IF NOT EXISTS idx_list_subs_sub ON list_subscribers(subscriber_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS list_subscribers; DROP TABLE IF EXISTS lists")
			return err
		},
	},
	{
		ID: "009_create_campaigns",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS campaigns (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					subject TEXT,
					from_email TEXT,
					from_name TEXT,
					reply_to TEXT,
					tenant_id TEXT,
					list_id TEXT,
					template_id TEXT,
					content TEXT,
					status TEXT NOT NULL DEFAULT 'draft',
					scheduled_at TEXT,
					sent_at TEXT,
					created_at TEXT NOT NULL,
					updated_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_campaigns_tenant ON campaigns(tenant_id);
				CREATE INDEX IF NOT EXISTS idx_campaigns_status ON campaigns(status);

				CREATE TABLE IF NOT EXISTS campaign_recipients (
					campaign_id TEXT NOT NULL,
					subscriber_id TEXT NOT NULL,
					email TEXT NOT NULL,
					status TEXT NOT NULL DEFAULT 'pending',
					sent_at TEXT,
					opened_at TEXT,
					clicked_at TEXT,
					bounced_at TEXT,
					PRIMARY KEY (campaign_id, subscriber_id),
					FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE,
					FOREIGN KEY (subscriber_id) REFERENCES subscribers(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_recipients_campaign ON campaign_recipients(campaign_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS campaign_recipients; DROP TABLE IF EXISTS campaigns")
			return err
		},
	},
	{
		ID: "010_create_suppressions",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS suppressions (
					id TEXT PRIMARY KEY,
					email TEXT NOT NULL,
					tenant_id TEXT,
					reason TEXT NOT NULL,
					source TEXT,
					created_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_suppressions_email ON suppressions(email);
				CREATE INDEX IF NOT EXISTS idx_suppressions_tenant ON suppressions(tenant_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS suppressions")
			return err
		},
	},
	{
		ID: "011_create_webhooks",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS webhooks (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					url TEXT NOT NULL,
					events TEXT,
					tenant_id TEXT,
					secret TEXT,
					is_active INTEGER NOT NULL DEFAULT 1,
					created_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_webhooks_tenant ON webhooks(tenant_id);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS webhooks")
			return err
		},
	},
	{
		ID: "012_create_events",
		Up: func(ctx context.Context, db database.Database) error {
			query := `
				CREATE TABLE IF NOT EXISTS events (
					id TEXT PRIMARY KEY,
					type TEXT NOT NULL,
					source TEXT,
					tenant_id TEXT,
					data TEXT,
					processed INTEGER NOT NULL DEFAULT 0,
					created_at TEXT NOT NULL
				);
				CREATE INDEX IF NOT EXISTS idx_events_type ON events(type);
				CREATE INDEX IF NOT EXISTS idx_events_tenant ON events(tenant_id);
				CREATE INDEX IF NOT EXISTS idx_events_processed ON events(processed);
			`
			_, err := db.Exec(ctx, query)
			return err
		},
		Down: func(ctx context.Context, db database.Database) error {
			_, err := db.Exec(ctx, "DROP TABLE IF EXISTS events")
			return err
		},
	},
}
