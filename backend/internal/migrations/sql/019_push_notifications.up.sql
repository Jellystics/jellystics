-- 019: Web Push playback notifications for admins using the installed PWA.
--
-- push_keys: the VAPID key pair, generated once by Jellystics (single row).
CREATE TABLE IF NOT EXISTS push_keys (
  id          int PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  public_key  text NOT NULL,
  private_key text NOT NULL
);

-- push_subscriptions: one row per device that enabled notifications. Tied to
-- the login session: logging out (or a revoked Jellyfin token) removes it.
CREATE TABLE IF NOT EXISTS push_subscriptions (
  id              bigserial PRIMARY KEY,
  auth_session_id text NOT NULL REFERENCES auth_sessions (id) ON DELETE CASCADE,
  user_id         text NOT NULL,
  endpoint        text NOT NULL UNIQUE,
  p256dh          text NOT NULL,
  auth            text NOT NULL,
  lang            text NOT NULL DEFAULT 'en',
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_push_subscriptions_session ON push_subscriptions (auth_session_id);
