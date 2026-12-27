# 中育新问卷（iQuery）签名协议（IQ-REQ-V1 / IQ-RESP-V1）

本文档描述中育新问卷（开发代号 iQuery）前端与后端之间实际使用的签名协议。除 `/healthz` 和静态资源外，所有 `/api/v1/*` 请求和响应都遵循本协议，包括握手、登录、公开填写、错误响应和 CSV 导出。

## 1. 目标与密码学算法

- 传输层必须使用 HTTPS（`localhost` 开发除外）。签名解决完整性与重放问题，不替代 TLS 的保密性。
- 客户端每个页面会话生成临时 **ECDSA P-256** 签名密钥对和临时 **ECDH P-256** 密钥对。
- 服务端持有长期 **ECDSA P-256** 签名私钥（`signing.private_key_file`，首次启动自动生成并持久化）。
- 握手完成后，双方通过 ECDH + HKDF-SHA256 派生方向独立的请求、响应密钥，后续使用 **HMAC-SHA256**。
- 所有二进制值使用 **base64url（无填充）**，所有哈希为 SHA-256 的小写十六进制。
- ECDSA 签名使用 SHA-256 摘要，签名值为 Web Crypto 的固定宽度 `r || s`（64 字节）。
- 时间戳是 Unix 毫秒字符串。允许的时钟偏差为 ±5 分钟。

固定算法标识：

| 标识 | 用途 |
|---|---|
| `client-ecdsa-p256-sha256` | 握手请求 |
| `session-hmac-sha256` | 已建立会话后的请求和响应 |
| `server-ecdsa-p256-sha256` | 握手响应；无法使用会话密钥时的响应/错误 |

## 2. 握手

### 2.1 客户端准备

每次页面会话生成：

1. 临时 ECDSA P-256 密钥对。公钥以 SPKI DER 的 base64url 表示。
2. 临时 ECDH P-256 密钥对。公钥以未压缩点（65 字节，`0x04 || X || Y`）的 base64url 表示。
3. 随机 128 位 nonce 和当前毫秒时间戳。

请求体：

```json
{
  "clientSigningKey": "<SPKI DER base64url>",
  "clientEcdhKey": "<uncompressed point base64url>",
  "timestamp": 1767225600000,
  "nonce": "<base64url>"
}
```

请求头：

| 请求头 | 说明 |
|---|---|
| `X-IQ-Alg` | `client-ecdsa-p256-sha256` |
| `X-IQ-Timestamp` | 毫秒时间戳，必须与请求体一致 |
| `X-IQ-Nonce` | 随机 nonce，必须与请求体一致；16–96 个 URL 安全字符 |
| `X-IQ-Signature` | 对规范化请求字符串的 ECDSA 签名 |

请求路径固定为 `POST /api/v1/handshake`。

### 2.2 规范化请求字符串

各字段使用单个换行符 `\n` 连接，末尾不加换行：

```text
IQ-REQ-V1
<alg>
<METHOD>
<host>
<path>
<canonicalQuery>
<timestamp>
<nonce>
<sessionId>
<bodySha256Hex>
```

- `METHOD` 大写。
- `host` 小写，包含端口，取实际请求的 API 主机名（即浏览器发送给 API 的 HTTP `Host` 头）。同源时例如 `localhost:8080`；前后端分域时是 API 域名（例如 `iqueryapi.loshop.com.cn`），不是前端页面域名。
- `path` 为 URL 中的转义路径（如 `/api/v1/handshake`）。
- 握手时 `sessionId` 为空字符串。
- `bodySha256Hex` 是原始请求体字节的 SHA-256。

规范化 query 规则：去掉开头的 `?`，按 `&` 拆分，丢弃空片段，对片段按字节序排序，再用 `&` 连接。没有 query 时为空字符串。签名使用的是 URL 中实际编码后的片段，不做二次解码或重编码。

所有 `/api/v1/*` 的 GET 请求必须额外带一个非空的 `ran` 查询参数（前端每次请求生成新的随机值，例如 `?ran=...`；已有 query 时追加为 `&ran=...`）。`ran` 必须出现在规范化 query 和签名中。缺失或为空时，服务端在签名验证通过后返回 `400 RAN_REQUIRED`。POST、PATCH、DELETE 不要求该参数；页面导航、静态资源和 `/healthz` 不在 API 签名范围内。

### 2.3 服务端校验与响应

服务端验证签名、时间窗、nonce 一致性，并用全局 nonce 缓存拒绝重放。校验通过后生成服务端 ECDH 临时密钥对，计算共享密钥并返回：

```json
{
  "sessionId": "<随机值>",
  "serverEcdhPublicKey": "<uncompressed point base64url>",
  "serverSigningPublicKey": "<SPKI DER base64url>",
  "serverSigningKeyId": "k1",
  "serverNonce": "<base64url>",
  "expiresAt": "2026-12-27T08:00:00Z"
}
```

`expiresAt` 是握手会话的绝对过期时间。空闲过期时间由配置 `auth.guest_idle_minutes` 控制。

握手响应使用服务端长期 ECDSA 私钥签名，算法标识为 `server-ecdsa-p256-sha256`。服务端签名响应额外带有 `X-IQ-Server-Key`，值为服务端签名公钥（SPKI DER base64url）。

### 2.4 会话密钥派生

1. 客户端使用自己的 ECDH 私钥与服务端 `serverEcdhPublicKey` 计算 32 字节共享密钥。
2. `salt = UTF8(clientNonce + "|" + serverNonce)`。
3. 使用 HKDF-SHA256：
   - 请求密钥：`info = UTF8("iquery/v1/request")`
   - 响应密钥：`info = UTF8("iquery/v1/response")`
   - 各派生 32 字节，分别导入为 HMAC-SHA256 密钥。

会话 ID 不参与派生，但会出现在后续请求的规范化字符串中。

## 3. 会话内请求

请求头：

| 请求头 | 说明 |
|---|---|
| `X-IQ-Alg` | `session-hmac-sha256` |
| `X-IQ-Session` | 握手返回的 `sessionId` |
| `X-IQ-Timestamp` | 当前毫秒时间戳 |
| `X-IQ-Nonce` | 每条请求唯一的随机 nonce |
| `X-IQ-Signature` | 使用请求密钥计算的 HMAC-SHA256 |

规范化字符串与 2.2 节相同，`sessionId` 填当前会话 ID。HMAC 的输入是规范化字符串的 UTF-8 字节。

服务端步骤：

1. 查找会话；缺失或过期时使用服务端长期密钥签名错误响应。
2. 校验 `X-IQ-Alg`、时间戳、nonce 格式。
3. 用会话请求密钥验证 HMAC。
4. 在会话 nonce 集合中登记 nonce（至少保留 10 分钟），重复即返回 `SIGN_REPLAY`。
5. 更新会话空闲过期时间。管理员会话和管理员 Cookie 绑定。

任一校验失败均返回带签名的 JSON 错误，例如 `SIGNATURE_INVALID`、`SIGN_SESSION_INVALID`、`SIGN_TIMESTAMP_INVALID`。客户端遇到这些 `SIGN_*` 错误会清除本地会话、重新握手并重试一次。

## 4. 响应签名

响应头：

| 响应头 | 说明 |
|---|---|
| `X-IQ-Alg` | `session-hmac-sha256` 或 `server-ecdsa-p256-sha256` |
| `X-IQ-Response-Timestamp` | 服务端签名时的毫秒时间戳 |
| `X-IQ-Response-Nonce` | 服务端随机 nonce |
| `X-IQ-Response-Signature` | HMAC-SHA256 或 ECDSA P-256 签名 |
| `X-IQ-Server-Key` | 仅服务端 ECDSA 响应携带，用于验签 |
| `X-Request-Id` | 请求追踪 ID；错误体中也包含 `requestId` |

规范化响应字符串：

```text
IQ-RESP-V1
<alg>
<status>
<timestamp>
<nonce>
<requestNonce>
<bodySha256Hex>
```

- `status` 是 HTTP 状态码的十进制字符串。
- `requestNonce` 是该响应所对应请求的 `X-IQ-Nonce`。这防止响应被移接到另一条请求上。
- `bodySha256Hex` 是实际发送的响应体字节的 SHA-256。CSV 导出按完整文件字节计算。
- 所有 API 错误响应（4xx/5xx）同样签名；panic 恢复后的 500 也走同一个签名响应函数。

客户端先读取响应头和原始字节，验证签名与时间戳，再解析 JSON 或生成下载。验签失败时不会使用、解析或下载响应内容。

当会话密钥可用时，包括业务错误在内的响应优先使用 `session-hmac-sha256`。缺少会话、会话已过期或握手失败时使用 `server-ecdsa-p256-sha256`，由服务端长期私钥签名。

反向代理自身生成的 502/504 页面不属于应用响应，无法签名；客户端按网络或协议错误处理。

## 5. 服务端公钥信任

默认情况下，前端信任服务端签名响应携带的 `X-IQ-Server-Key`，这属于基于 HTTPS 的首次使用信任（TOFU）。一旦握手成功，会话密钥只由本次握手派生；后续使用会话密钥的响应不再依赖 `X-IQ-Server-Key`。

可选做法是在构建前端时固定服务端公钥：

1. 运行 `iquery public-key -config configs/config.yaml` 获取 `public_key_base64url`。
2. 设置环境变量 `VITE_SERVER_SIGNING_PUBLIC_KEY` 后重新构建前端。
3. 配置固定公钥后，任何 `X-IQ-Server-Key` 或握手响应中的公钥与它不一致都会被拒绝。

轮换服务端签名私钥后，如果没有固定公钥，前端可继续使用新的服务端公钥；如果固定了公钥，必须用新公钥重新构建前端。私钥丢失会导致旧会话失效，但数据库中的问卷和答卷不受影响。

## 6. 会话、Cookie 与恢复

- 匿名填写会话和管理员会话共用握手流程；登录成功后当前会话升级为管理员会话，并延长有效期。
- 管理员登录还会设置 `HttpOnly`、`SameSite=Lax`、`Path=/api/v1/admin` 的 Cookie。管理接口同时要求签名会话和匹配的 Cookie；仅窃取 Cookie 不能调用接口。
- 管理端配置 `auth.admin_idle_minutes`、`auth.admin_absolute_hours`；填写端配置 `auth.guest_idle_minutes`、`auth.guest_absolute_hours`。
- 会话、nonce 缓存、握手防重放缓存全部存放在进程内存中。服务重启后会话失效：公开填写页重新握手，管理员重新登录。SQLite 中的问卷与答卷不受影响。

## 7. 跨域部署

- 前后端分域部署时，后端 `server.cors_allowed_origins` 必须列出前端的精确来源，例如 `https://iquery.loshop.com.cn`。不支持 `*`，也不会对未列出的来源返回 CORS 允许头。
- 对白名单来源，后端返回 `Access-Control-Allow-Origin`、`Access-Control-Allow-Credentials: true`，并在实际 API 响应上通过 `Access-Control-Expose-Headers` 暴露验签所需的 `X-IQ-*` 响应头。
- 浏览器发出的 CORS 预检 `OPTIONS` 请求不属于业务 API 调用，不参与签名；预检通过后的实际请求仍必须带完整签名。
- 前端所有 API 请求使用 `credentials: "include"`。正式前端 `iquery.loshop.com.cn` 与 API `iqueryapi.loshop.com.cn` 同属 `loshop.com.cn`，`SameSite=Lax` 的管理端 Cookie 可以正常携带。
- Cloudflare Pages 的 `*.pages.dev` 预览域名与 API 不同站：公开填写可用，但管理端 Cookie 不会跨站发送；管理端操作请使用正式前端域名。
- 跨域时签名规范化字符串里的 `host` 使用 API 域名；`Origin` 不参与签名，但由服务端 CORS 白名单单独限制。

## 8. 实现位置

- 后端规范化与签名：`backend/internal/protocol/protocol.go`、`backend/internal/server/middleware.go`、`backend/internal/server/handshake.go`、`backend/internal/server/response.go`
- 前端规范化、握手与验签：`frontend/src/api/crypto.ts`、`frontend/src/api/client.ts`
- 反向代理必须保留原始 `Host`，否则 `host` 字段不一致会导致签名校验失败。
