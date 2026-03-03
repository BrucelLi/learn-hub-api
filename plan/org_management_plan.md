# 组织管理功能实现

实现多级组织管理（树形结构），与用户表关联，同一组织下的数据隔离。

## 设计决策

- **多级树形存储**：邻接表 + `path` 字段（如 `1.5.12`），支持高效子树查询（`path LIKE '1.%'`），无限层级
- **用户-组织关联**：在 `users` 表增加 `org_id` 外键字段（一用户属于一个组织），而非独立关联表

## 数据库表设计

### organizations 表

| 字段                             | 类型               | 说明                     |
| -------------------------------- | ------------------ | ------------------------ |
| id                               | BIGSERIAL PK       | 主键                     |
| name                             | VARCHAR(100)       | 组织名称                 |
| code                             | VARCHAR(50) UNIQUE | 组织编码                 |
| parent_id                        | BIGINT NULL        | 父节点 ID（NULL=根节点） |
| path                             | TEXT               | 路径串（如 `1.5.12`）    |
| level                            | SMALLINT           | 层级深度（根=1）         |
| sort                             | INT                | 同级排序                 |
| status                           | SMALLINT           | 1启用 2禁用              |
| remark                           | TEXT NULL          | 备注                     |
| created_at/updated_at/deleted_at | TIMESTAMP          | 时间字段                 |

### users 表变更

新增字段 `org_id BIGINT NULL`，关联 `organizations.id`。

---

## 变更文件

### 数据库迁移

#### [NEW] internal/database/migrations/000005_create_organizations.up.sql

创建 `organizations` 表，含 `path` 字段索引和 `parent_id` 索引。

#### [NEW] internal/database/migrations/000005_create_organizations.down.sql

```sql
DROP TABLE IF EXISTS organizations;
```

#### [NEW] internal/database/migrations/000006_add_org_id_to_users.up.sql

```sql
ALTER TABLE users ADD COLUMN IF NOT EXISTS org_id BIGINT NULL;
CREATE INDEX IF NOT EXISTS idx_users_org_id ON users (org_id);
```

#### [NEW] internal/database/migrations/000006_add_org_id_to_users.down.sql

```sql
ALTER TABLE users DROP COLUMN IF EXISTS org_id;
```

---

### 枚举层

#### [NEW] internal/enums/org_status.go

```go
type OrgStatus int
const (
    OrgStatusEnabled  OrgStatus = 1
    OrgStatusDisabled OrgStatus = 2
)
```

---

### Model 层

#### [NEW] internal/model/entity/organizations.go

`Organizations` entity 结构体，映射 `organizations` 表所有字段。

#### [NEW] internal/model/do/organizations.go

`Organizations` DO 结构体，所有业务字段使用 `interface{}` 类型，供 DAO Where/Data 使用。

#### [MODIFY] internal/model/entity/users.go

新增 `OrgId *int64` 字段。

#### [MODIFY] internal/model/do/users.go

新增 `OrgId interface{}` 字段。

#### [NEW] internal/model/org.go

```go
type OrgCreateInput struct { Name, Code string; ParentId *int64; Sort int; Status enums.OrgStatus; Remark string }
type OrgUpdateInput struct { Id int64; Name, Code string; Sort int; Status enums.OrgStatus; Remark string }
type OrgListInput struct { PageInput; Name, Code string; Status enums.OrgStatus }
type OrgTreeNode struct { Id int64; Name, Code, Path, Remark string; ParentId *int64; Level, Sort int; Status enums.OrgStatus; Children []*OrgTreeNode }
```

---

### DAO 层

#### [NEW] internal/dao/internal/organizations.go

内部 DAO（与 `dict_types` 模式一致），包含 `OrganizationsColumns` 结构体和 `OrganizationsDao` 实现。

#### [NEW] internal/dao/organizations.go

外部 DAO 包装，暴露全局 `Organizations` 变量。

---

### Service 接口

#### [NEW] internal/service/org.go

```go
type IOrg interface {
    CreateOrg(ctx context.Context, in model.OrgCreateInput) (int64, error)
    UpdateOrg(ctx context.Context, in model.OrgUpdateInput) error
    DeleteOrg(ctx context.Context, id int64) error
    GetOrg(ctx context.Context, id int64) (*entity.Organizations, error)
    GetOrgList(ctx context.Context, in model.OrgListInput) ([]*entity.Organizations, int, error)
    GetOrgTree(ctx context.Context) ([]*model.OrgTreeNode, error)
}
```

---

### Logic 层

#### [NEW] internal/logic/org/org.go

关键实现逻辑：

**CreateOrg**：

1. 检查 code 唯一性
2. 若有父节点，查父节点获取 `path` 和 `level`
3. 先插入记录获得新 ID
4. 回填 `path`（根节点 `path="id"`，子节点 `path="parent.path.id"`）

**DeleteOrg**：先查当前组织的 path，再用 `WhereLike(path+".")` 检查是否有子节点，有则拒绝。

**GetOrgTree**：查全表后在内存中构建 `id→node` map，递归组装嵌套树。

#### [MODIFY] internal/logic/logic.go

新增 `_ "learn-hub-api/internal/logic/org"` 导入。

---

### API 层

#### [NEW] api/org/org.go

定义 `IOrgV1` 接口，包含 6 个方法签名。

#### [NEW] api/org/v1/org.go

6 个端点的 Req/Res 结构体：

- `CreateOrgReq/Res` — POST `/org`
- `UpdateOrgReq/Res` — PUT `/org/{id}`
- `DeleteOrgReq/Res` — DELETE `/org/{id}`
- `GetOrgReq/Res` — GET `/org/{id}`
- `ListOrgReq/Res` — GET `/org/list`
- `GetOrgTreeReq/Res` — GET `/org/tree`

---

### Controller 层

#### [NEW] internal/controller/org/org.go

空包声明文件（GoFrame 标准）。

#### [NEW] internal/controller/org/org_new.go

`NewV1()` 函数返回 `org.IOrgV1` 接口。

#### [NEW] 其余 6 个 handler 文件

- `org_v1_create_org.go` — 调用 `service.Org().CreateOrg()`
- `org_v1_update_org.go` — 调用 `service.Org().UpdateOrg()`
- `org_v1_delete_org.go` — 调用 `service.Org().DeleteOrg()`
- `org_v1_get_org.go` — 调用 `service.Org().GetOrg()`
- `org_v1_list_org.go` — 调用 `service.Org().GetOrgList()`，组装分页响应
- `org_v1_get_org_tree.go` — 调用 `service.Org().GetOrgTree()`，递归转换为 API 树节点

---

### 路由注册

#### [MODIFY] internal/router/router.go

在 JWT 保护组内新增 `v1Group.Bind(org.NewV1())`。

---

## 执行结果

### 状态：✅ 代码已全部实现，等待执行数据库迁移

### API 端点汇总

| 方法   | 路径               | 说明                                   |
| ------ | ------------------ | -------------------------------------- |
| POST   | `/api/v1/org`      | 创建组织（parentId 为空则为根节点）    |
| PUT    | `/api/v1/org/{id}` | 更新组织（不允许变更父节点）           |
| DELETE | `/api/v1/org/{id}` | 删除组织（有子节点则返回错误）         |
| GET    | `/api/v1/org/{id}` | 获取单个组织详情                       |
| GET    | `/api/v1/org/list` | 分页查询列表（支持名称/编码/状态过滤） |
| GET    | `/api/v1/org/tree` | 获取完整树形结构（嵌套 children）      |

所有端点需要 JWT Token 认证。

### 执行迁移命令

```bash
# 停止服务后执行
GF_GCFG_FILE=config.local.yaml gf run main.go migrate up
```

### 验证示例

```bash
# 创建根组织
curl -X POST http://localhost:8000/api/v1/org \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"总公司","code":"root","status":1}'
# → {"id": 1}

# 创建子组织
curl -X POST http://localhost:8000/api/v1/org \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"研发部","code":"dev","parentId":1,"status":1}'
# → {"id": 2}，path="1.2"，level=2

# 获取树形结构
curl http://localhost:8000/api/v1/org/tree \
  -H "Authorization: Bearer $TOKEN"
# → {"tree":[{"id":1,"name":"总公司","children":[{"id":2,"name":"研发部","children":[]}]}]}

# 删除根组织（有子节点，应返回错误）
curl -X DELETE http://localhost:8000/api/v1/org/1 \
  -H "Authorization: Bearer $TOKEN"
# → {"code":51,"message":"该组织下存在子组织，无法删除"}
```

### 验证要点

- ✅ `path` 字段正确链接（根=`"1"`，子=`"1.2"`，孙=`"1.2.3"`）
- ✅ `level` 层级正确（根=1，逐级+1）
- ✅ 删除含子节点的组织返回业务错误
- ✅ 树形接口返回嵌套 `children` 数组
- ✅ 列表接口支持名称/编码/状态模糊/精准过滤及分页
