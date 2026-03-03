# 实现用户登录功能

实现基于账号（用户名/手机号）+ 密码的登录逻辑，登录成功后返回 JWT Token。

## 登录流程

```mermaid
sequenceDiagram
    participant C as 前端
    participant Ctrl as Controller
    participant Svc as Service/Logic
    participant DB as Database
    participant JWT as JWT Utility

    C->>Ctrl: POST /api/v1/public/login {account, password}
    Ctrl->>Svc: Login(ctx, LoginInput)
    Svc->>DB: 通过 username 或 phone 查询用户
    alt 用户不存在
        Svc-->>Ctrl: 错误: 账号或密码错误
    end
    Svc->>Svc: 检查用户状态 (是否禁用/注销)
    Svc->>Svc: bcrypt.CompareHashAndPassword 验证密码
    alt 密码不匹配
        Svc-->>Ctrl: 错误: 账号或密码错误
    end
    Svc->>JWT: BuildClaims + GenerateToken
    Svc-->>Ctrl: 返回 token
    Ctrl-->>C: {code:0, data:{token:"xxx"}}
```

## 变更文件

### Service 层

#### [MODIFY] internal/service/auth.go

- 在 `IAuth` 接口中添加 `Login` 方法
- 新增 `LoginInput` 结构体（Account、Password）

```diff
 type (
     IAuth interface {
         Register(ctx context.Context, in *RegisterInput) (out *entity.Users, err error)
+        Login(ctx context.Context, in *LoginInput) (token string, err error)
     }

+    LoginInput struct {
+        Account  string // 用户名或手机号
+        Password string
+    }
+
     RegisterInput struct { ... }
 )
```

---

### Logic 层

#### [MODIFY] internal/logic/auth/auth.go

添加 `Login` 方法和 `checkPassword` 辅助方法：

1. **Login 方法**：
   - 通过 `username` 或 `phone` 查询用户（使用 `WhereOr`）
   - 检查用户状态是否为 `UserStatusActive`
   - 使用 `bcrypt.CompareHashAndPassword` 验证密码
   - 从配置文件读取 JWT secret、过期时间、issuer
   - 调用 `utility.BuildClaims` + `utility.GenerateToken` 生成 token

2. **checkPassword 方法**：
   - 封装 `bcrypt.CompareHashAndPassword`

> 安全要求：登录失败时统一返回「账号或密码错误」，不区分"用户不存在"和"密码错误"，防止用户枚举攻击。

---

### Controller 层

#### [MODIFY] internal/controller/auth/auth_v1_login.go

- 移除 `CodeNotImplemented` 占位逻辑
- 调用 `service.Auth().Login()` 并返回 token

---

### API 层 & 路由

`LoginReq`/`LoginRes` 和路由已经定义好，**无需修改**。

## 执行结果

### 状态：✅ 已完成

### 修改的文件

| 文件                                        | 变更内容                                                       |
| ------------------------------------------- | -------------------------------------------------------------- |
| `internal/service/auth.go`                  | 添加 `Login` 方法到 `IAuth` 接口 + `LoginInput` 结构体         |
| `internal/logic/auth/auth.go`               | 实现 `Login`（查用户→校状态→验密码→生成JWT）和 `checkPassword` |
| `internal/controller/auth/auth_v1_login.go` | 调用 `service.Auth().Login()` 返回 token                       |

### 验证方式

```bash
# 使用用户名登录
curl -X POST http://127.0.0.1:8000/api/v1/public/login \
  -H "Content-Type: application/json" \
  -d '{"account":"已注册的用户名","password":"对应密码"}'

# 期望返回: {"code":0,"message":"OK","data":{"token":"eyJhbG..."}}
```

验证场景：

- ✅ 正确账号密码 → 返回 token
- ✅ 错误密码 → 返回「账号或密码错误」
- ✅ 不存在的账号 → 返回「账号或密码错误」（同一提示，防枚举攻击）
- ✅ 被禁用的账号 → 返回「账号已被禁用或注销」
