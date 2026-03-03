ALTER TABLE users ADD COLUMN IF NOT EXISTS org_id BIGINT NULL;

COMMENT ON COLUMN users.org_id IS '所属组织ID，关联 organizations.id';

CREATE INDEX IF NOT EXISTS idx_users_org_id ON users (org_id);
