CREATE INDEX IF NOT EXISTS idx_events_club_status ON events(club_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_events_creator ON events(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_events_tags ON events USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_event_time ON comments(event_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_club_time ON audit_events(club_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
