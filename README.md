# Cherry Pick Permissions Manager

## 快速开始

### 环境要求

- Go 1.23+
- Docker (可选)

## 开发指南

### 项目结构

```
├── cmd/cherry-pick-manager/    # 主程序入口
├── pkg/
│   ├── config/                 # 配置管理
│   ├── github/                 # GitHub API 客户端
│   ├── sync/                   # 权限同步逻辑
│   └── webhook/                # Webhook 处理
├── configs/                    # 配置文件目录
└── scripts/                    # 构建文件
```

### 本地开发

1. **克隆仓库**

   ```bash
   git clone https://github.com/ti-chi-bot/cherry-pick-permissions.git
   cd cherry-pick-permissions
   ```

2. **安装依赖**

   ```bash
   go mod download
   ```

3. **设置环境变量**

   ```bash
   export GITHUB_TOKEN="your_github_token_here"
   ```

4. **运行测试**

   ```bash
   go test ./... -v
   ```

5. **构建并运行**

   ```bash
   # 构建
   go build -o cherry-pick-manager ./cmd/cherry-pick-manager

   # 运行同步模式
   ./cherry-pick-manager -mode=sync -config-dir=./configs

   # 运行webhook模式
   ./cherry-pick-manager -mode=webhook -port=8080
   ```

### 本地测试

````bash
# 测试webhook触发完整流程
./scripts/test-local.sh

## 配置说明

### 配置文件格式

在 `configs/` 目录下创建 YAML 配置文件：

```yaml

repositories:
  - repo: "ti-chi-bot/tidb"
    collaborators:
      maintainer:
        permission: "maintain"
        members: ["user1", "user2"]
      reviewer:
        permission: "triage"
        members: ["user3", "user4"]
      contributor:
        permission: "read"
        members: ["user5", "user6"]
````

### 配置字段说明

#### 仓库配置字段

- `repo`: 仓库名称，格式为 `owner/repo`
- `collaborators`: 角色配置

#### 角色配置字段

- `permission`: 权限级别，使用 GitHub 标准权限：
  - `read`: 只读权限（查看代码、提交 Issue）
  - `triage`: 分类权限（管理 Issues 和 PR，但不能修改代码）
  - `write`: 写入权限（推送代码、创建和合并 PR）
  - `maintain`: 维护权限（管理仓库设置、分支保护规则等）
  - `admin`: 管理权限（完全控制仓库）
- `members`: 该角色的成员用户名列表

### 配置验证

系统会自动验证：

- YAML 格式正确性
- 仓库名称格式
- 协作者是否属于目标组织
- 协作者列表无重复

## Webhook 配置

### GitHub Webhook 设置

1. 在 GitHub 仓库设置中创建 Webhook
2. 设置 Payload URL: `https://your-domain.com/webhook`
3. 选择事件类型: `Pull requests`
4. 设置 Content type: `application/json`

### Webhook 事件处理

系统监听以下事件：

- PR 合并事件 (`pull_request` + `closed` + `merged`)
- 自动验证配置并同步权限

### 测试 Webhook

```bash
# 发送测试请求
curl -X POST \
  -H "Content-Type: application/json" \
  -H "X-GitHub-Event: pull_request" \
  -d '{"action":"closed","pull_request":{"merged":true}}' \
  http://localhost:8080/webhook
```
