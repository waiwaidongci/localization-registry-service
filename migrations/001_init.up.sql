CREATE TABLE tenants (id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL);
CREATE TABLE locales (tenant_id TEXT NOT NULL, code TEXT NOT NULL, fallback_code TEXT, PRIMARY KEY (tenant_id, code));
CREATE TABLE resources (id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, locale TEXT NOT NULL, status TEXT NOT NULL, version INT NOT NULL, etag TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL);
CREATE TABLE message_entries (resource_id TEXT NOT NULL, msg_key TEXT NOT NULL, template TEXT NOT NULL, description TEXT, PRIMARY KEY(resource_id,msg_key));
CREATE TABLE glossary_terms (tenant_id TEXT NOT NULL, source TEXT NOT NULL, forbidden TEXT NOT NULL, PRIMARY KEY(tenant_id,source));
CREATE TABLE validation_results (id TEXT PRIMARY KEY, resource_id TEXT NOT NULL, ok BOOLEAN NOT NULL, issues JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL);
CREATE TABLE releases (id TEXT PRIMARY KEY, resource_id TEXT NOT NULL, channel TEXT NOT NULL, version INT NOT NULL, state TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL);
CREATE INDEX resources_tenant_locale ON resources(tenant_id, locale);
CREATE INDEX releases_resource_channel ON releases(resource_id, channel, version DESC);
