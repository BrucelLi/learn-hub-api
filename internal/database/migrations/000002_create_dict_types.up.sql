CREATE TABLE IF NOT EXISTS dict_types
(
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    code       VARCHAR(50)  NOT NULL,
    status     SMALLINT     DEFAULT 1,
    remark     VARCHAR(500) NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP    NULL,
    CONSTRAINT uniq_dict_types_code UNIQUE (code)
);

COMMENT ON COLUMN dict_types.id IS '字典类型ID，自增主键';
COMMENT ON COLUMN dict_types.name IS '字典名称';
COMMENT ON COLUMN dict_types.code IS '字典类型编码 (e.g. sys_user_sex)';
COMMENT ON COLUMN dict_types.status IS '状态，1：启用；2: 禁用';
COMMENT ON COLUMN dict_types.remark IS '备注';
COMMENT ON COLUMN dict_types.created_at IS '创建时间';
COMMENT ON COLUMN dict_types.updated_at IS '更新时间';
COMMENT ON COLUMN dict_types.deleted_at IS '删除时间';