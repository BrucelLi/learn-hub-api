CREATE TABLE IF NOT EXISTS dict_data
(
    id         BIGSERIAL PRIMARY KEY,
    dict_code  VARCHAR(50)  NOT NULL,
    sort       INT          DEFAULT 0,
    label      VARCHAR(100) NOT NULL,
    value      VARCHAR(100) NOT NULL,
    is_default SMALLINT     DEFAULT 0,
    status     SMALLINT     DEFAULT 1,
    remark     VARCHAR(500) NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP    NULL
);

CREATE INDEX idx_dict_data_dict_code ON dict_data (dict_code);

COMMENT ON COLUMN dict_data.id IS '字典数据ID，自增主键';
COMMENT ON COLUMN dict_data.dict_code IS '关联的字典类型编码';
COMMENT ON COLUMN dict_data.sort IS '排序 (数字越小越靠前)';
COMMENT ON COLUMN dict_data.label IS '字典标签 (显示名)';
COMMENT ON COLUMN dict_data.value IS '字典键值 (存储值)';
COMMENT ON COLUMN dict_data.is_default IS '是否默认，1：是；0: 否';
COMMENT ON COLUMN dict_data.status IS '状态，1：启用；2: 禁用';
COMMENT ON COLUMN dict_data.remark IS '备注';
COMMENT ON COLUMN dict_data.created_at IS '创建时间';
COMMENT ON COLUMN dict_data.updated_at IS '更新时间';
COMMENT ON COLUMN dict_data.deleted_at IS '删除时间';
