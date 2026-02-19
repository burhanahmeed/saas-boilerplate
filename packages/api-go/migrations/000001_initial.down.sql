-- Drop tables in reverse order
DROP INDEX IF EXISTS idx_invitations_team_id;
DROP INDEX IF EXISTS idx_subscriptions_team_id;
DROP INDEX IF EXISTS idx_sessions_expires_at;
DROP INDEX IF EXISTS idx_sessions_token;
DROP INDEX IF EXISTS idx_sessions_user_id;
DROP INDEX IF EXISTS idx_team_members_user_id;
DROP INDEX IF EXISTS idx_team_members_team_id;
DROP INDEX IF EXISTS idx_users_email;

DROP TABLE IF EXISTS invitations;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS team_members;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS users;

-- Drop enum types
DROP TYPE IF EXISTS subscription_tier;
DROP TYPE IF EXISTS subscription_status;
DROP TYPE IF EXISTS team_role;
