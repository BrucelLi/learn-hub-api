CREATE TABLE IF NOT EXISTS users
(
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(50) NOT NULL,
    nickname      VARCHAR(50) NULL,
    img           TEXT NULL,
    phone         VARCHAR(30) NULL,
    email         VARCHAR(50) NULL,
    sex           SMALLINT     NOT NULL DEFAULT 3,
    password_hash VARCHAR(255) NOT NULL,
    status        SMALLINT     DEFAULT 1,
    created_at    TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at    TIMESTAMP NULL
);

COMMENT ON COLUMN users.id IS '用户唯一标识，自增主键';
COMMENT ON COLUMN users.username IS '用户名';
COMMENT ON COLUMN users.nickname IS '昵称（可为空）';
COMMENT ON COLUMN users.img IS '用户头像 URL（可为空）';
COMMENT ON COLUMN users.email IS '用户邮箱（可为空）';
COMMENT ON COLUMN users.phone IS '手机号（可为空）';
COMMENT ON COLUMN users.sex IS '用户性别，1=男，2=女，3=未指定（默认）';
COMMENT ON COLUMN users.password_hash IS '用户密码的哈希值';
COMMENT ON COLUMN users.status IS '用户状态，1：启用；2: 禁用；3: 注销';
COMMENT ON COLUMN users.created_at IS '创建时间，默认为当前时间';
COMMENT ON COLUMN users.updated_at IS '更新时间，默认为当前时间';
COMMENT ON COLUMN users.deleted_at IS '删除时间';