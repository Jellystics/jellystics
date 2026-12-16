-- 020: count the consecutive plain progress reports (playing, no pause or
-- seek) of a play. A client is only treated as reporting periodically after
-- several in a row: pause / unpause / seek reports of an event-only client
-- are check-ins too and can come close together.
ALTER TABLE jf_activity_watchdog
  ADD COLUMN IF NOT EXISTS "RegularCheckIns" integer NOT NULL DEFAULT 0;
