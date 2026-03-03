CREATE TABLE IF NOT EXISTS organizations
(
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    code       VARCHAR(50)  NOT NULL,
    parent_id  BIGINT       NULL,
    path       TEXT         NOT NULL DEFAULT '',
    level      SMALLINT     NOT NULL DEFAULT 1,
    sort       INT          NOT NULL DEFAULT 0,
    status     SMALLINT     NOT NULL DEFAULT 1,
    remark     TEXT         NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP    NULL,
    CONSTRAINT uq_organizations_code UNIQUE (code)
);

COMMENT ON TABLE organizations IS '组织表';
COMMENT ON COLUMN organizations.id IS '组织ID，自增主键';
COMMENT ON COLUMN organizations.name IS '组织名称';
COMMENT ON COLUMN organizations.code IS '组织编码（唯一）';
COMMENT ON COLUMN organizations.parent_id IS '父节点ID，NULL表示根节点';
COMMENT ON COLUMN organizations.path IS '从根到当前节点的ID路径，如 "1.5.12"';
COMMENT ON COLUMN organizations.level IS '层级深度，根节点为1';
COMMENT ON COLUMN organizations.sort IS '同级排序，数字越小越靠前';
COMMENT ON COLUMN organizations.status IS '状态：1启用 2禁用';
COMMENT ON COLUMN organizations.remark IS '备注';
COMMENT ON COLUMN organizations.created_at IS '创建时间';
COMMENT ON COLUMN organizations.updated_at IS '更新时间';
COMMENT ON COLUMN organizations.deleted_at IS '软删除时间';

CREATE INDEX IF NOT EXISTS idx_organizations_parent_id ON organizations (parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_path ON organizations (path);
