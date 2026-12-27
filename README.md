# 中育新问卷（iQuery）

中育新问卷（开发代号 iQuery）是一个可自托管的问卷收集系统：管理端创建问卷并发布链接，填写者直接打开 `/vm/{code}` 匿名填写，管理端查看统计、答卷明细并导出 CSV。界面使用 Naive UI 原生组件，主题不覆盖任何默认变量。

## 功能

- 后端 Go + Gin，前端 Vue 3 + TypeScript + Vite + Pinia + Naive UI。
- SQLite（WAL）+ 进程内会话，单实例部署；服务端嵌入构建后的前端静态文件。
- 不提供注册接口或注册页面。管理员账号只来自配置文件，支持 bcrypt 哈希（推荐）或明文密码。
- 公开填写地址：`/vm/{code}`；`code` 为随机 8 位字符，不使用自增编号。
- 填写中的答案按问卷暂存在浏览器 `localStorage`，退出后再次打开链接可恢复；提交成功后自动清除。草稿只保存在当前浏览器和设备上。
- 题型：单选、多选、下拉选择、单行填空、多行填空、评分（3–10 星）。
- 必答、多选最少/最多选择数量、文本最小/最大长度。
- 单选和多选支持管理员启用“其它”：
  - 开关默认关闭；启用后在选项末尾出现“其它”和行内输入框。
  - 选中“其它”必须填写非空内容，默认最多 200 字，可配置为 1–1000 字。
  - “其它”计入单选/多选的数量限制，并单独存储、统计和导出。
  - 下拉选择、填空和评分不支持“其它”。
- 问卷状态：草稿 → 已发布 → 已关闭；已关闭可重新开放。
- 已有答卷后锁定题目结构、选项、“其它”设置和必答规则，仍可修改标题、说明、提交提示和时间设置；可复制新问卷后改题。
- 结果统计、答卷明细分页、按题目查看回答、CSV 导出（UTF-8 带 BOM，提交时间按 UTC+8 输出）。
- 所有 `/api/v1/*` 请求和响应均签名，包括登录、公开填写、错误响应和 CSV；握手使用临时 ECDSA 密钥，之后使用会话派生的 HMAC 密钥。详见 [签名协议](docs/signature-protocol.md)。
- 登录、提交、握手有内存限流；支持 HttpOnly 管理端 Cookie、CSP 等安全响应头。

首版不包含：矩阵题、排序题、级联题、逻辑跳转、配额、抽奖、模板市场、微信集成、多人权限、XLSX 导出和注册功能。

## 目录

```text
backend/
  cmd/iquery/            服务入口、hash-password、public-key 命令
  internal/server/       Gin 路由、签名、会话、问卷、答卷、统计、导出
  internal/config/       YAML 配置加载与校验
  internal/model/        GORM 数据模型
  internal/webui/dist/   前端构建产物（由 pnpm build 生成）
frontend/                Vue 3 前端
configs/config.example.yaml
configs/config.docker.example.yaml
configs/config.production.example.yaml
docs/signature-protocol.md
Dockerfile
docker-compose.yml
```

## 快速开始（本机）

环境要求：Go 1.26+、Node.js 20+、pnpm 10+。

1. 准备配置：

   ```bash
   cp configs/config.example.yaml configs/config.yaml
   ```

   示例配置中的管理员账号是 `admin`，示例密码是 `change-me`，**部署前必须更换**。

2. 生成密码哈希并写入 `configs/config.yaml` 的 `admin.users[].password_hash`：

   ```bash
   # 先完成第 4 步的后端构建，然后运行：
   ./backend/iquery hash-password
   ```

   也可以直接写 `password: "明文密码"`，服务启动时会警告；明文会留在配置文件中，不推荐。

3. 构建前端（输出到 `backend/internal/webui/dist`，供 Go 嵌入）：

   ```bash
   pnpm --dir frontend install
   pnpm --dir frontend build
   ```

4. 构建后端：

   ```bash
   # Linux / macOS
   go build -C backend -o iquery ./cmd/iquery

   # Windows
   go build -C backend -o iquery.exe ./cmd/iquery
   ```

5. 从仓库根目录启动：

   ```bash
   # Linux / macOS
   ./backend/iquery serve -config configs/config.yaml

   # Windows PowerShell
   .\backend\iquery.exe serve -config .\configs\config.yaml
   ```

   打开 `http://localhost:8080`。默认配置文件路径是 `configs/config.yaml`，也可以用 `-config` 或环境变量 `IQUERY_CONFIG` 指定。

启动时可以用 `-p`（或 `-port`）覆盖监听端口，例如：

```bash
./backend/iquery serve -config configs/config.yaml -p 9000
```

`-p` 只替换 `server.listen` 的端口并保留主机部分：配置为 `127.0.0.1:8080` 时传 `-p 9000` 会监听 `127.0.0.1:9000`。端口必须是 1–65535 的整数；不传则使用配置值。

### 前端开发模式

1. 启动后端（例如监听 `127.0.0.1:8080`）。
2. 启动 Vite：

   ```bash
   # 后端不在 8080 时指定实际地址
   IQUERY_API_TARGET=http://127.0.0.1:8080 pnpm --dir frontend dev
   ```

   打开 `http://localhost:5173`。Vite 代理保留浏览器原始的 `Host` 头，因为它是请求签名的一部分；不要把代理配置改成改变 `Host` 的模式。

### 前端 API 地址选择

前端在运行时按 `window.location.hostname` 选择 API 根地址：

| 前端访问域名 | 使用的 API 根地址 |
|---|---|
| `iquery.loshop.com.cn` | `https://iqueryapi.loshop.com.cn` |
| `localhost`、`127.0.0.1`、`::1` | 同源 `/api`（Vite 代理或本地 Go 服务） |
| 其他非本地域名（包括 Cloudflare Pages 预览域名） | `https://iqueryapi.loshop.com.cn` |

- 正式域名规则直接写在前端代码中，Cloudflare Pages 不需要为 API 地址配置构建变量。
- 本地可用 `VITE_DEV_API_BASE` 指向另一个本地 API；所有环境都可用 `VITE_API_BASE_URL` 强制覆盖。这两个变量只在构建时生效。
- 前端跨域请求会携带 Cookie，因此 API 的 `server.cors_allowed_origins` 必须包含前端的精确来源，否则浏览器预检会失败。
- 跨域时签名里的 `host` 是实际 API 域名 `iqueryapi.loshop.com.cn`，不是前端页面域名。

### 服务端签名公钥固定（可选）

默认前端通过 HTTPS 响应中的 `X-IQ-Server-Key` 首次信任并校验服务端签名。要在构建时固定公钥：

```bash
./backend/iquery public-key -config configs/config.yaml
# 取输出中的 public_key_base64url，然后重新构建前端：
VITE_SERVER_SIGNING_PUBLIC_KEY="<public_key_base64url>" pnpm --dir frontend build
```

固定公钥后，更换服务端签名私钥必须同时用新公钥重新构建前端。环境变量只在构建时生效，不会写入运行中的后端。

## 配置说明

`configs/config.yaml` 和 `configs/config.docker.yaml` 已被 `.gitignore` 忽略，不应提交。完整示例见 [configs/config.example.yaml](configs/config.example.yaml)。

| 配置项 | 说明 |
|---|---|
| `server.listen` | 监听地址，例如 `127.0.0.1:8080` 或容器内 `0.0.0.0:8080`；启动参数 `-p` 可覆盖端口并保留主机 |
| `server.mode` | `release`（生产）、`debug` 或 `test`；仅 `release` 启用严格 CSP |
| `server.public_base_url` | 可选，外部访问地址 |
| `server.trusted_proxies` | 反向代理 IP/CIDR 列表；直连保持空数组 |
| `server.cors_allowed_origins` | 允许携带凭证跨域调用 API 的前端来源列表，格式为精确的 `scheme://host[:port]`；同源部署留空，不支持 `*` |
| `server.cookie_secure` | HTTPS 部署时设为 `true`，管理端 Cookie 加 `Secure` |
| `server.ip_hash_salt` | 答卷来源 IP 哈希盐；留空则每次启动随机生成 |
| `database.path` | SQLite 文件路径；运行时会自动创建目录、开启 WAL 并迁移表结构 |
| `signing.private_key_file` | 服务端 P-256 私钥 PEM 文件；文件不存在时自动生成，请持久化备份 |
| `signing.key_id` | 服务端签名密钥标识的展示值 |
| `admin.users` | 管理员列表；每项写 `username` 和 `password_hash`（或 `password`） |
| `auth.*` | 填写端/管理端会话的空闲与绝对有效期 |

账号和密码值可以写成 `${ENV_NAME}` 从环境变量读取。配置文件中的 bcrypt 哈希不需要做环境展开；只有完整的 `${...}` 值会被展开，因此字面量 bcrypt 哈希中的 `$` 不会被误处理。

生成密码哈希：

```bash
./backend/iquery hash-password
```

交互终端中输入不会回显，并会要求确认；也可以从标准输入管道传入一行密码。

## 签名协议

所有 `/api/v1/*` 请求与响应都带签名：

1. 页面会话先用临时 ECDSA P-256 密钥签名握手请求，服务端返回由长期私钥签名的响应和临时 ECDH 公钥。
2. 双方通过 ECDH + HKDF-SHA256 派生方向独立的请求/响应 HMAC 密钥。
3. 后续请求和响应使用 HMAC-SHA256，覆盖方法、Host、路径、排序后的 query、时间戳、nonce、会话 ID 和请求体哈希；响应额外绑定 HTTP 状态码与对应请求 nonce。
4. 缺少有效会话时的错误响应用服务端长期私钥签名。

完整字段、规范化字符串、错误码和密钥派生步骤见 [docs/signature-protocol.md](docs/signature-protocol.md)。

重要约束：

- 浏览器需要 Web Crypto 的 ECDSA/ECDH/HKDF 能力，必须通过 HTTPS 或 `localhost` 访问。
- 反向代理必须保留 API 域名对应的原始 `Host`；否则签名中的 `host` 不一致。
- 前后端分域时，前端 Origin 必须加入 `server.cors_allowed_origins`；后端只对该白名单返回 CORS 头并暴露 `X-IQ-*` 签名响应头。CORS 预检 OPTIONS 不属于业务 API 调用，不参与签名。
- 签名不等于加密，登录密码等仍依赖 HTTPS 保密。
- 固定服务端公钥是可选加固；不固定时采用基于 HTTPS 的首次使用信任。

## API 概览

所有接口都位于 `/api/v1`，成功响应为 `{"data": ...}`，错误响应为：

```json
{ "error": { "code": "SIGNATURE_INVALID", "message": "请求签名无效" }, "requestId": "..." }
```

所有 `/api/v1` 下的 GET 接口都必须携带非空的 `ran` 查询参数（例如 `?ran=...`）。前端会为每次 GET 自动追加新的随机 `ran` 值；该参数参与规范化 query 和请求签名，缺失时后端返回 `400 RAN_REQUIRED`。页面导航、静态资源和 `/healthz` 不属于 API GET，不受此约束。

公开接口：

| 方法与路径 | 说明 |
|---|---|
| `POST /handshake` | 建立签名会话，使用客户端临时 ECDSA 密钥签名 |
| `GET /public/surveys/{code}` | 获取可填写的问卷 |
| `POST /public/surveys/{code}/submissions` | 提交答卷 |

管理接口（需要管理员会话和 Cookie）：

| 方法与路径 | 说明 |
|---|---|
| `POST /admin/session` / `DELETE /admin/session` | 登录 / 退出 |
| `GET /admin/me` | 当前管理员 |
| `GET|POST /admin/surveys` | 列表 / 创建 |
| `GET|PATCH|DELETE /admin/surveys/{id}` | 详情 / 保存 / 删除草稿 |
| `POST /admin/surveys/{id}/publish|close|reopen|duplicate` | 发布 / 关闭 / 重新开放 / 复制 |
| `GET /admin/surveys/{id}/results/summary` | 题目统计 |
| `GET /admin/surveys/{id}/results/submissions` | 答卷分页，支持 `page`、`pageSize` |
| `GET /admin/surveys/{id}/results/submissions/{submissionId}` | 单份答卷 |
| `GET /admin/surveys/{id}/export?format=csv` | 导出 CSV |

## “其它”选项规则

- 仅 `single` 和 `multiple` 题型可启用；`select` 不支持。
- 启用后，服务端在规范化题目时把 `otherMaxLength` 限制在 1–1000；未启用时固定为 0。
- 单选题：普通选项与“其它”合计只能选 1 个；多选题：合计数量参与最少/最多选择校验。
- 选择“其它”后 `otherText` 去首尾空白，空内容拒绝，长度按 Unicode 码点计算。
- 数据中 `optionIds` 与 `otherSelected`/`otherText` 分开存储；统计时“其它”单独计数并列出具体内容，CSV 中写作 `其它：用户填写内容`。
- 已经产生答卷后，该设置和其他题目结构一起锁定。

## 部署

### 生产部署对应关系

- 前端：`https://iquery.loshop.com.cn`，部署到 Cloudflare Pages。
- 后端 API：`https://iqueryapi.loshop.com.cn`，使用下文的生产配置示例启动，并放在 HTTPS 反向代理后。
- 前端会自动调用生产 API；后端必须配置 `cors_allowed_origins: ["https://iquery.loshop.com.cn"]` 和 `cookie_secure: true`。

### 生产后端（iqueryapi.loshop.com.cn）

```bash
cp configs/config.production.example.yaml configs/config.production.yaml
# 修改管理员密码哈希、ip_hash_salt、trusted_proxies 等
./backend/iquery serve -config configs/config.production.yaml
```

`configs/config.production.yaml` 含真实密钥，不要提交到 Git。生产环境需要：

- 给 `iqueryapi.loshop.com.cn` 配置 HTTPS 证书，反向代理转发到后端的 `server.listen` 地址。
- 反向代理保留 `Host: iqueryapi.loshop.com.cn`（通常是 `proxy_set_header Host $host`）。
- 在 `server.cors_allowed_origins` 中列出 `https://iquery.loshop.com.cn`；其他前端来源（如正式启用的 Cloudflare Pages 预览域名）要单独加入。
- 把实际代理 IP/CIDR 写入 `server.trusted_proxies`，否则限流会按代理 IP 统计。
- 设置 `cookie_secure: true`，否则浏览器不会在跨子域的 HTTPS 管理请求中携带 Cookie。

管理端 Cookie 为 `SameSite=Lax`。正式前端和 API 同属 `loshop.com.cn`，可以正常使用；Cloudflare Pages 的 `*.pages.dev` 预览域名与 API 不同站，公开填写可工作，但管理端登录 Cookie 不会在跨站预览域名下发送，后台操作请使用正式前端域名。

### Cloudflare Pages（前端）

在 Cloudflare Pages 中把 Git 仓库的 **Root directory** 设为 `frontend`，然后使用：

| 设置 | 值 |
|---|---|
| Framework preset | Vite（或 None） |
| Build command | `pnpm build:pages` |
| Build output directory | `dist` |
| 环境变量 | `NODE_VERSION=20.18.0`（如 Pages 未读取 `.node-version`，请手动设置） |

- `pnpm build:pages` 输出到 `frontend/dist`，不影响本地/后端嵌入使用的 `backend/internal/webui/dist`。
- `frontend/public/_redirects` 已包含 `/* /index.html 200`，所以 `/vm/{code}`、`/admin` 等路径直接打开或刷新会回退到 SPA。
- 正式前端域名和 API 地址无需环境变量；预览或其它前端域名会自动使用生产 API，可用 Pages 环境变量 `VITE_API_BASE_URL` 覆盖。
- 跨域调用还要求 API 的服务端配置了对应的 `cors_allowed_origins`，只部署前端不够。

### Docker Compose

```bash
cp configs/config.docker.example.yaml configs/config.docker.yaml
# 编辑 configs/config.docker.yaml，至少更换管理员密码哈希和 ip_hash_salt
docker compose up -d --build
```

配置从宿主机只读挂载到容器 `/app/config.yaml`，SQLite 和签名私钥存放在命名卷 `iquery-data` 的 `/app/data`。示例 Docker 配置默认监听 `0.0.0.0:8080` 且 `cookie_secure: false`，适合先在 `http://localhost:8080` 验证；正式环境请在 HTTPS 反向代理后把 `cookie_secure` 改为 `true` 并设置真实的 `public_base_url`。

如需构建时固定服务端公钥，可在构建前设置 `VITE_SERVER_SIGNING_PUBLIC_KEY` 环境变量，Compose 会把它作为构建参数传给前端。镜像内的 `iquery` 也可直接用于生成哈希：

```bash
docker compose run --rm iquery hash-password
```

### HTTPS 反向代理

生产环境必须在 Caddy、Nginx 等反向代理后启用 HTTPS，并把代理地址写入 `server.trusted_proxies`。`iqueryapi.loshop.com.cn` 的 Nginx 至少需要：

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Real-IP $remote_addr;
}
```

不要改写 `Host`（不要随意设置 `proxy_set_header Host $proxy_host`），否则签名校验会失败。Docker 端口映射下，代理来源地址可能是 Docker 网关而不是 `127.0.0.1`，请按实际网络填写 `trusted_proxies`；配置错误通常表现为所有填写者共用同一个限流计数。

### 单实例与备份

- 会话、nonce 和限流数据都在内存中，因此只支持单进程实例；重启后管理员需要重新登录，公开填写页会自动重新握手。
- SQLite 使用 WAL 和 `busy_timeout`。不要直接复制正在写入的 `.db` 文件做备份；请使用 SQLite 在线备份（如 `VACUUM INTO 'backup.db'`）或在停止服务后连同 WAL 相关文件一起复制。
- 持久化保存 `data/iquery.db` 与签名私钥文件。修改管理员密码不需要重启服务以外的数据库操作，但需要重启进程使配置生效。
- 需要多实例或更高并发写入时，应改用 PostgreSQL，并增加共享的会话/nonce 存储（如 Redis）；当前版本未实现这一模式。

## 界面

- `/login`：管理员登录，无注册入口。
- `/admin`：问卷列表、状态、答卷数、链接复制、复制问卷、删除草稿。
- `/admin/surveys/{id}/edit`：问卷设置、题目编辑、题型切换、选项排序、启用“其它”、预览、发布/关闭/重新开放。
- `/admin/surveys/{id}/results`：统计、答卷明细、单份答卷详情、CSV 导出。
- `/vm/{code}`：公开填写页，移动端优先；问卷关闭或不存在时显示对应提示。

界面使用 Naive UI 原生浅色主题和官方默认主题色，中文 locale；没有覆盖主题变量，也没有自定义圆角、阴影或卡片重绘。已发布的问卷在产生首份答卷前仍可调整题目；产生答卷后，编辑页题目控件会禁用并显示锁定提示。

## 已知边界

- 公开填写不要求登录，也没有验证码；当前通过 IP 限流、最小必填和签名会话降低滥用，但无法完全阻止重复提交。
- 首版没有“同一人只能提交一次”的强约束，也没有答卷撤回、逻辑跳转、配额和导出 XLSX。
- 文本类答案在统计页最多预览最近 10 条，完整内容请查看答卷明细或导出 CSV。
- 时间选择器按浏览器本地时区显示；CSV 中的提交时间统一输出为 UTC+8。
