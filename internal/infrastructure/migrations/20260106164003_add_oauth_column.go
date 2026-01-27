
package migrations
import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)
func init() {
	Migrations = append(Migrations, addOauthColumn)
}
var addOauthColumn = &Migration{
	Title: "20260106164003_add_oauth_column.go",
	Up: func(pgPool *pgxpool.Pool) error {
		_, err := pgPool.Exec(context.Background(),`
					ALTER TABLE users 
			ADD COLUMN IF NOT EXISTS google_id TEXT UNIQUE,
			ADD COLUMN IF NOT EXISTS provider TEXT DEFAULT 'local',
			ADD COLUMN IF NOT EXISTS is_oauth_user BOOLEAN DEFAULT FALSE;

			-- Make password_hash nullable for OAuth users
			ALTER TABLE users 
			ALTER COLUMN password_hash DROP NOT NULL;

			-- Create index for faster OAuth lookups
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

			ALTER TABLE users 
			DROP COLUMN IF EXISTS is_oauth_user,
			DROP COLUMN IF EXISTS provider,
			DROP COLUMN IF EXISTS google_id;

			ALTER TABLE users 
			ALTER COLUMN password_hash SET NOT NULL;
		`)
		if err != nil {
			return err
		}
		return nil
	},
}
