
package migrations
import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)
func init() {
	Migrations = append(Migrations, createUsers)
}
var createUsers = &Migration{
	Title: "20260106163919_create_users.go",
	Up: func(pgPool *pgxpool.Pool) error {
		_, err := pgPool.Exec(context.Background(),`
		CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    google_id TEXT UNIQUE,
    provider TEXT DEFAULT 'local',
    is_oauth_user BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id);
CREATE INDEX IF NOT EXISTS idx_users_provider ON users(provider);
		`)
		if err != nil {
			return err
		}
		return nil
	},
	Down: func(pgPool *pgxpool.Pool) error {
		_, err := pgPool.Exec(context.Background(), `
		DROP INDEX IF EXISTS idx_users_provider;
		DROP INDEX IF EXISTS idx_users_google_id;
		DROP TABLE IF EXISTS users;
		`)
		if err != nil {
			return err
		}
		return nil
	},
}
