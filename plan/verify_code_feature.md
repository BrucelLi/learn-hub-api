# 验证码发送功能 — 实现计划与执行结果

> 日期：2026-02-24

---

## 一、需求概述

实现一套通用的验证码发送服务，支持多业务类型（注册、重置密码等）和多发送通道（邮件、短信），具备：

- **防暴力发送**：基于 Redis 的频率限制（每目标每分钟 1 次 + 每小时 10 次 + 每天 20 次）
- **验证码 Redis 存储**：按业务类型区分 Key 和过期时间
- **发送历史持久化**：数据库记录每次发送详情，便于审计追溯

### 注意事项

- 当前实现中验证码**仅打印到日志**，不实际发送邮件/短信。后续可接入邮件服务（SMTP / SendGrid）或短信服务后替换发送逻辑。
- 频率限制策略默认为：同一目标（邮箱/手机号）**60 秒内不可重发、每小时最多 10 次、每天最多 20 次**。

---

## 二、架构设计

### 请求流程

```
POST /api/v1/public/send-verify-code
    │
    ▼
Controller (auth_v1_send_verify_code.go)
    │  根据 channel 确定 target（email 或 phone）
    ▼
service.VerifyCode().SendCode()
    │
    ├─ 1. 频率限制检查（Redis INCR + EXPIRE，三级窗口）
    │     ├─ verify_code:limit:{channel}:{target}:minute  → 60秒，最多1次
    │     ├─ verify_code:limit:{channel}:{target}:hour    → 3600秒，最多10次
    │     └─ verify_code:limit:{channel}:{target}:day     → 86400秒，最多20次
    │
    ├─ 2. 生成6位随机数字验证码
    │
    ├─ 3. 存储到 Redis
    │     └─ Key: verify_code:{bizType}:{channel}:{target}
    │        过期时间按 bizType 区分（register=10min, reset_password=15min）
    │
    ├─ 4. 发送验证码（当前仅日志输出，预留 TODO 接口）
    │
    └─ 5. 记录发送历史到 verify_code_log 表
```

### Redis Key 设计

| 用途       | Key 格式                                      | 过期时间                 |
| ---------- | --------------------------------------------- | ------------------------ |
| 验证码存储 | `verify_code:{bizType}:{channel}:{target}`    | 按业务类型（10~15 分钟） |
| 分钟限流   | `verify_code:limit:{channel}:{target}:minute` | 60 秒                    |
| 小时限流   | `verify_code:limit:{channel}:{target}:hour`   | 3600 秒                  |
| 天限流     | `verify_code:limit:{channel}:{target}:day`    | 86400 秒                 |

---

## 三、数据库设计

### verify_code_log 表

```sql
CREATE TABLE IF NOT EXISTS verify_code_log
(
    id         BIGSERIAL PRIMARY KEY,
    target     VARCHAR(100) NOT NULL,   -- 接收方（邮箱地址或手机号）
    channel    VARCHAR(10)  NOT NULL DEFAULT 'email', -- 发送通道：email / sms
    code       VARCHAR(10)  NOT NULL,   -- 验证码
    biz_type   VARCHAR(30)  NOT NULL,   -- 业务类型：register / reset_password
    ip         VARCHAR(50)  NULL,       -- 发送方 IP
    status     SMALLINT     NOT NULL DEFAULT 1, -- 1=成功 2=失败
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

---

## 四、API 定义

### POST /api/v1/public/send-verify-code

**请求体：**

```go
type SendVerifyCodeReq struct {
    g.Meta  `path:"/send-verify-code" tags:"Auth" method:"post" summary:"Send verify code"`
    Email   string `v:"required-without:Phone|email|max-length:100" dc:"email address (required when channel=email)"`
    Phone   string `v:"required-without:Email|phone|max-length:20" dc:"phone number (required when channel=sms)"`
    Channel string `v:"required|in:email,sms" dc:"send channel: email or sms"`
    BizType string `v:"required|in:register,reset_password" dc:"business type"`
}
```

**注册接口同步更新**(RegisteredReq 增加字段)：

```go
Email      string `v:"required|email|max-length:100" dc:"user email"`
VerifyCode string `v:"required|length:6,6" dc:"email verify code"`
```

---

## 五、枚举与常量

### 业务类型

| 枚举值                     | 值               | 过期时间 |
| -------------------------- | ---------------- | -------- |
| VerifyCodeBizRegister      | `register`       | 10 分钟  |
| VerifyCodeBizResetPassword | `reset_password` | 15 分钟  |

### 发送通道

| 枚举值                 | 值      |
| ---------------------- | ------- |
| VerifyCodeChannelEmail | `email` |
| VerifyCodeChannelSMS   | `sms`   |

### 频率限制常量

| 常量                      | 值  |
| ------------------------- | --- |
| VerifyCodeRateLimitMinute | 1   |
| VerifyCodeRateLimitHour   | 10  |
| VerifyCodeRateLimitDay    | 20  |

### 错误码

| 常量                      | 值   | 说明         |
| ------------------------- | ---- | ------------ |
| CodeVerifyCodeTooFrequent | 4101 | 发送过于频繁 |
| CodeVerifyCodeSendFailed  | 4102 | 发送失败     |
| CodeVerifyCodeInvalid     | 4103 | 验证码错误   |
| CodeVerifyCodeExpired     | 4104 | 验证码已过期 |

---

## 六、配置项

在 `config.local.yaml` 中新增：

```yaml
verifyCode:
  register:
    expire: 600 # 过期时间，秒（10分钟）
    length: 6
  resetPassword:
    expire: 900 # 过期时间，秒（15分钟）
    length: 6
  rateLimit:
    minute: 1 # 每分钟最大发送次数
    hour: 10 # 每小时最大发送次数
    day: 20 # 每天最大发送次数
```

---

## 七、变更文件清单

### 新建文件（10 个）

| 文件路径                                                              | 说明                               |
| --------------------------------------------------------------------- | ---------------------------------- |
| `internal/database/migrations/000004_create_verify_code_log.up.sql`   | 数据库迁移 — 创建表                |
| `internal/database/migrations/000004_create_verify_code_log.down.sql` | 数据库迁移 — 回滚                  |
| `internal/enums/verify_code.go`                                       | 枚举：BizType、Channel、ExpireMap  |
| `internal/consts/verify_code.go`                                      | 常量：Redis 前缀、频率限制、错误码 |
| `internal/service/verify_code.go`                                     | Service 接口                       |
| `internal/logic/verify_code/verify_code.go`                           | 核心业务逻辑                       |
| `internal/model/entity/verify_code_log.go`                            | Entity 模型                        |
| `internal/model/do/verify_code_log.go`                                | Data Object 模型                   |
| `internal/dao/internal/verify_code_log.go`                            | DAO 内部实现                       |
| `internal/dao/verify_code_log.go`                                     | DAO 外部包装                       |

### 修改文件（4 个）

| 文件路径                                               | 变更内容                                                                          |
| ------------------------------------------------------ | --------------------------------------------------------------------------------- |
| `api/auth/v1/auth.go`                                  | RegisteredReq 增加 Email/VerifyCode，SendVerifyCodeReq 增加 Phone/Channel/BizType |
| `internal/controller/auth/auth_v1_send_verify_code.go` | 实现控制器方法                                                                    |
| `internal/logic/logic.go`                              | 增加 verify_code 包导入                                                           |
| `manifest/config/config.local.yaml`                    | 新增 verifyCode 配置节                                                            |

---

## 八、验证结果

- ✅ `go vet ./...` 编译验证通过，无任何错误

---

## 九、后续待办

1. **运行数据库迁移** — 执行 `000004_create_verify_code_log.up.sql` 创建表
2. **重新生成枚举** — 运行 `gf gen enums` 更新 `boot_enums.go`
3. **接入邮件/短信服务** — 替换 `doSend()` 中的日志输出为真实发送
4. **API 手动测试** — 重启服务后通过 Swagger 或 curl 测试

### 测试命令参考

```bash
# 发送邮箱验证码
curl -X POST http://localhost:8000/api/v1/public/send-verify-code \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "channel": "email", "bizType": "register"}'

# 发送短信验证码
curl -X POST http://localhost:8000/api/v1/public/send-verify-code \
  -H "Content-Type: application/json" \
  -d '{"phone": "13800138000", "channel": "sms", "bizType": "register"}'

# 频率限制测试：60秒内重发同一请求，预期返回错误
```
