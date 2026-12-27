package server

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"log"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"iquery/internal/config"
	"iquery/internal/protocol"
	"iquery/internal/session"
	"iquery/internal/signutil"
)

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

func (a *App) securityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if a.cfg.Server.IsProduction() {
			c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		}
		if a.cfg.Server.SecureCookies() {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

const (
	corsAllowHeaders  = "Accept, Content-Type, X-IQ-Alg, X-IQ-Session, X-IQ-Timestamp, X-IQ-Nonce, X-IQ-Signature"
	corsExposeHeaders = "X-IQ-Alg, X-IQ-Response-Timestamp, X-IQ-Response-Nonce, X-IQ-Response-Signature, X-IQ-Server-Key, X-Request-Id, Content-Disposition"
)

// corsMiddleware enables credentialed cross-origin API calls only for the
// exact frontend origins configured in server.cors_allowed_origins.
func (a *App) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}
		c.Header("Vary", "Origin")
		normalized, err := config.NormalizeOrigin(origin)
		allowed := false
		if err == nil {
			_, allowed = a.allowedOrigins[normalized]
		}
		isPreflight := c.Request.Method == http.MethodOptions &&
			c.GetHeader("Access-Control-Request-Method") != "" &&
			isAPIPath(c.Request.URL.Path)
		if allowed {
			c.Header("Access-Control-Allow-Origin", normalized)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Expose-Headers", corsExposeHeaders)
		}
		if isPreflight {
			if allowed {
				c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", corsAllowHeaders)
				c.Header("Access-Control-Max-Age", "600")
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (a *App) recoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				requestID := c.GetString(ctxRequestID)
				log.Printf("panic requestId=%s path=%s: %v\n%s", requestID, c.Request.URL.Path, recovered, debug.Stack())
				if c.Writer.Written() {
					c.Abort()
					return
				}
				if isAPIPath(c.Request.URL.Path) {
					a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
				} else {
					c.AbortWithStatus(http.StatusInternalServerError)
				}
			}
		}()
		c.Next()
	}
}

// apiSignatureMiddleware verifies every /api/v1 request except the signed
// handshake, and prepares the response signing context.
func (a *App) apiSignatureMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodPost && c.Request.URL.Path == "/api/v1/handshake" {
			c.Next()
			return
		}
		c.Set(ctxRequestID, randomRequestID())
		c.Set(ctxRequestNonce, c.GetHeader("X-IQ-Nonce"))
		a.setServerSignContext(c)

		body, err := readLimitedBody(c.Request, maxBodyBytes)
		if errors.Is(err, errBodyTooLarge) {
			a.apiError(c, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "请求内容过大")
			c.Abort()
			return
		}
		if err != nil {
			a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "读取请求内容失败")
			c.Abort()
			return
		}
		c.Set(ctxBody, body)
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		now := time.Now()
		sessionID := strings.TrimSpace(c.GetHeader("X-IQ-Session"))
		if sessionID == "" || len(sessionID) > 128 {
			a.apiError(c, http.StatusUnauthorized, "SIGN_SESSION_MISSING", "缺少签名会话，请刷新页面后重试")
			c.Abort()
			return
		}
		view, ok := a.sessions.Lookup(sessionID, now)
		if !ok {
			a.apiError(c, http.StatusUnauthorized, "SIGN_SESSION_INVALID", "签名会话已失效，请刷新页面后重试")
			c.Abort()
			return
		}
		a.setSessionSignContext(c, view)
		c.Set(ctxSession, view)

		alg := c.GetHeader("X-IQ-Alg")
		if alg != protocol.AlgSessionHMAC {
			a.apiError(c, http.StatusUnauthorized, "SIGN_ALGORITHM_INVALID", "签名算法不受支持")
			c.Abort()
			return
		}
		timestampText := strings.TrimSpace(c.GetHeader("X-IQ-Timestamp"))
		timestamp, err := strconv.ParseInt(timestampText, 10, 64)
		if err != nil || absDuration(now.Sub(time.UnixMilli(timestamp))) > signatureWindow {
			a.apiError(c, http.StatusUnauthorized, "SIGN_TIMESTAMP_INVALID", "请求时间戳无效或已过期")
			c.Abort()
			return
		}
		nonce := c.GetHeader("X-IQ-Nonce")
		if !isValidNonce(nonce) {
			a.apiError(c, http.StatusUnauthorized, "SIGN_NONCE_INVALID", "请求随机数无效")
			c.Abort()
			return
		}
		signature, err := signutil.B64Decode(c.GetHeader("X-IQ-Signature"))
		if err != nil || len(signature) != sha256.Size {
			a.apiError(c, http.StatusUnauthorized, "SIGNATURE_INVALID", "请求签名无效")
			c.Abort()
			return
		}

		canonical := protocol.RequestCanonical(
			alg,
			c.Request.Method,
			c.Request.Host,
			requestPath(c),
			protocol.CanonicalQuery(c.Request.URL.RawQuery),
			timestampText,
			nonce,
			sessionID,
			signutil.SHA256Hex(body),
		)
		if !signutil.HMACVerify(view.ReqKey, []byte(canonical), signature) {
			a.apiError(c, http.StatusUnauthorized, "SIGNATURE_INVALID", "请求签名无效")
			c.Abort()
			return
		}
		if !a.sessions.AcceptNonce(sessionID, nonce, now, nonceTTL) {
			a.apiError(c, http.StatusUnauthorized, "SIGN_REPLAY", "检测到重复请求，请重试")
			c.Abort()
			return
		}
		if view.Auth {
			a.sessions.Touch(sessionID, now, a.adminIdle())
		} else {
			a.sessions.Touch(sessionID, now, a.guestIdle())
		}
		if c.Request.Method == http.MethodGet {
			ran := strings.TrimSpace(c.Query("ran"))
			if ran == "" || len(ran) > 128 {
				a.apiError(c, http.StatusBadRequest, "RAN_REQUIRED", "GET 请求必须携带 ran 参数")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func (a *App) requireAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		view, ok := currentSession(c)
		if !ok || !view.Auth {
			a.apiError(c, http.StatusUnauthorized, "AUTH_REQUIRED", "请先登录管理端")
			c.Abort()
			return
		}
		cookie, err := c.Cookie(adminCookieName)
		if err != nil || cookie == "" || !session.ProofMatches(view.ProofHash, signutil.SHA256([]byte(cookie))) {
			a.apiError(c, http.StatusUnauthorized, "AUTH_REQUIRED", "登录状态已失效，请重新登录")
			c.Abort()
			return
		}
		c.Next()
	}
}

func requestPath(c *gin.Context) string {
	if path := c.Request.URL.EscapedPath(); path != "" {
		return path
	}
	return "/"
}

func absDuration(value time.Duration) time.Duration {
	if value < 0 {
		return -value
	}
	return value
}
