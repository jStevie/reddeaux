CREATE TABLE IF NOT EXISTS communities (
    id TEXT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    visibility TEXT NOT NULL DEFAULT 'public',
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_communities_slug ON communities(slug);
CREATE INDEX IF NOT EXISTS idx_communities_created_at ON communities(created_at DESC);

CREATE TABLE IF NOT EXISTS community_members (
    community_id TEXT NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'member',
    joined_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (community_id, user_id)
);

CREATE TABLE IF NOT EXISTS community_rules (
    id TEXT PRIMARY KEY,
    community_id TEXT NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    UNIQUE (community_id, position)
);

CREATE TABLE IF NOT EXISTS community_flairs (
    id TEXT PRIMARY KEY,
    community_id TEXT NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    label TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#64748b',
    position INTEGER NOT NULL DEFAULT 0,
    UNIQUE (community_id, kind, label)
);

CREATE TABLE IF NOT EXISTS user_community_flairs (
    community_id TEXT NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    flair_id TEXT NOT NULL REFERENCES community_flairs(id) ON DELETE CASCADE,
    PRIMARY KEY (community_id, user_id)
);

INSERT INTO system_settings (key, value, is_secret) VALUES
    ('routing.community_prefix', 'r', FALSE),
    ('routing.user_prefix', 'u', FALSE),
    ('feature.user_flairs', 'true', FALSE),
    ('feature.post_flairs', 'true', FALSE),
    ('storage.driver', 'local', FALSE),
    ('storage.bucket', 'reddeaux-media', FALSE),
    ('storage.region', 'us-east-1', FALSE),
    ('storage.endpoint', '', FALSE),
    ('storage.access_key', '', TRUE),
    ('storage.secret_key', '', TRUE),
    ('storage.max_upload_bytes', '10485760', FALSE),
    ('storage.allowed_mime', 'image/jpeg,image/png,image/gif,image/webp', FALSE)
ON CONFLICT (key) DO NOTHING;
