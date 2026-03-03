CREATE TABLE IF NOT EXISTS verify_code_log
(
    id         BIGSERIAL PRIMARY KEY,
    target     VARCHAR(100) NOT NULL,
    channel    VARCHAR(10)  NOT NULL DEFAULT 'email',
    code       VARCHAR(10)  NOT NULL,
    biz_type   VARCHAR(30)  NOT NULL,
    ip         VARCHAR(50)  NULL,
    status     SMALLINT     NOT NULL DEFAULT 1,
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_verify_code_log_target ON verify_code_log (target);
CREATE INDEX idx_verify_code_log_channel ON verify_code_log (channel);
CREATE INDEX idx_verify_code_log_biz_type ON verify_code_log (biz_type);
CREATE INDEX idx_verify_code_log_created_at ON verify_code_log (created_at);

COMMENT ON TABLE verify_code_log IS '验证码发送历史记录';
COMMENT ON COLUMN verify_code_log.id IS '主键';
COMMENT ON COLUMN verify_code_log.target IS '接收方（邮箱地址或手机号）';
COMMENT ON COLUMN verify_code_log.channel IS '发送通道：email / sms';
COMMENT ON COLUMN verify_code_log.code IS '验证码';
COMMENT ON COLUMN verify_code_log.biz_type IS '业务类型：register / reset_password 等';
COMMENT ON COLUMN verify_code_log.ip IS '发送方IP地址';
COMMENT ON COLUMN verify_code_log.status IS '发送状态，1=成功 2=失败';
COMMENT ON COLUMN verify_code_log.created_at IS '发送时间';
