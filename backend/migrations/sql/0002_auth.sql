CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    password_hash TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS roles (
    name TEXT PRIMARY KEY,
    description TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_name TEXT NOT NULL REFERENCES roles(name) ON DELETE CASCADE,
    assigned_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_name)
);

CREATE TABLE IF NOT EXISTS oauth_identities (
    provider TEXT NOT NULL,
    subject TEXT NOT NULL,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (provider, subject),
    UNIQUE (provider, user_id)
);

INSERT INTO roles (name, description) VALUES
    ('user', 'Standard community member'),
    ('moderator', 'Community moderator'),
    ('platform_admin', 'Global platform administrator')
ON CONFLICT (name) DO NOTHING;

INSERT INTO system_settings (key, value, is_secret) VALUES
    ('branding.name', 'Reddeaux', FALSE),
    ('auth.local.enabled', 'true', FALSE),
    ('auth.public_registration', 'false', FALSE),
    ('auth.oidc.enabled', 'false', FALSE),
    ('auth.oidc.provider', '', FALSE),
    ('auth.oidc.issuer', '', FALSE),
    ('auth.oidc.client_id', '', FALSE),
    ('auth.oidc.client_secret', '', TRUE),
    ('auth.oidc.redirect_url', '', FALSE),
    ('auth.github.enabled', 'false', FALSE),
    ('auth.github.client_id', '', FALSE),
    ('auth.github.client_secret', '', TRUE),
    ('auth.github.redirect_url', '', FALSE),
    ('auth.ecosystem.enabled', 'false', FALSE),
    ('auth.ecosystem.issuer', '', FALSE),
    ('auth.ecosystem.audience', '', FALSE),
    ('auth.ecosystem.jwks_url', '', FALSE),
    ('auth.ecosystem.introspection_url', '', FALSE),
    ('auth.ecosystem.introspection_token', '', TRUE),
    ('auth.cookie.domain', '', FALSE)
ON CONFLICT (key) DO NOTHING;
