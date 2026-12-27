package server

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/hkdf"

	"iquery/internal/protocol"
	"iquery/internal/signutil"
)

type handshakeRequest struct {
	ClientSigningKey string `json:"clientSigningKey"`
	ClientECDHKey    string `json:"clientEcdhKey"`
	Timestamp        int64  `json:"timestamp"`
	Nonce            string `json:"nonce"`
}

type handshakeResponse struct {
	SessionID              string    `json:"sessionId"`
	ServerECDHPublicKey    string    `json:"serverEcdhPublicKey"`
	ServerSigningPublicKey string    `json:"serverSigningPublicKey"`
	ServerSigningKeyID     string    `json:"serverSigningKeyId"`
	ServerNonce            string    `json:"serverNonce"`
	ExpiresAt              time.Time `json:"expiresAt"`
}

func (a *App) handleHandshake(c *gin.Context) {
	c.Set(ctxRequestID, randomRequestID())
	c.Set(ctxRequestNonce, c.GetHeader("X-IQ-Nonce"))
	a.setServerSignContext(c)

	now := time.Now()
	if !a.limiter.Allow("handshake:"+c.ClientIP(), 120, time.Minute, now) {
		a.apiError(c, http.StatusTooManyRequests, "RATE_LIMITED", "请求过于频繁，请稍后再试")
		return
	}

	body, err := readLimitedBody(c.Request, maxBodyBytes)
	if errors.Is(err, errBodyTooLarge) {
		a.apiError(c, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "请求内容过大")
		return
	}
	if err != nil {
		a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "读取请求内容失败")
		return
	}

	alg := c.GetHeader("X-IQ-Alg")
	if alg != protocol.AlgClientECDSA {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "握手算法不受支持")
		return
	}
	timestampText := strings.TrimSpace(c.GetHeader("X-IQ-Timestamp"))
	timestamp, err := strconv.ParseInt(timestampText, 10, 64)
	if err != nil || absDuration(now.Sub(time.UnixMilli(timestamp))) > signatureWindow {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_EXPIRED", "握手请求已过期，请重试")
		return
	}
	nonce := c.GetHeader("X-IQ-Nonce")
	if !isValidNonce(nonce) {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "握手随机数无效")
		return
	}

	var request handshakeRequest
	if err := json.Unmarshal(body, &request); err != nil {
		a.apiError(c, http.StatusBadRequest, "HANDSHAKE_INVALID", "握手请求格式不正确")
		return
	}
	if request.Timestamp != timestamp || request.Nonce != nonce {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "握手请求与签名头不一致")
		return
	}

	signingKey, err := signutil.PublicKeyFromB64(request.ClientSigningKey)
	if err != nil || signingKey.Curve != elliptic.P256() {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "客户端签名公钥无效")
		return
	}
	signature, err := signutil.B64Decode(c.GetHeader("X-IQ-Signature"))
	if err != nil || len(signature) != 64 {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "握手签名无效")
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
		"",
		signutil.SHA256Hex(body),
	)
	if !signutil.ECDSAVerifyRaw(signingKey, []byte(canonical), signature) {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "握手签名校验失败")
		return
	}
	if !a.handshakeReplay.Use(nonce, now, nonceTTL) {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_REPLAY", "握手请求已被使用，请重试")
		return
	}

	clientRaw, err := signutil.B64Decode(request.ClientECDHKey)
	if err != nil {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "客户端密钥交换公钥无效")
		return
	}
	clientECDH, err := ecdh.P256().NewPublicKey(clientRaw)
	if err != nil {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "客户端密钥交换公钥无效")
		return
	}
	serverECDH, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}
	shared, err := serverECDH.ECDH(clientECDH)
	if err != nil {
		a.apiError(c, http.StatusUnauthorized, "HANDSHAKE_INVALID", "密钥协商失败，请重试")
		return
	}
	serverNonce, err := signutil.RandomToken(16)
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}
	salt := []byte(nonce + "|" + serverNonce)
	requestKey, err := deriveKey(shared, salt, "iquery/v1/request")
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}
	responseKey, err := deriveKey(shared, salt, "iquery/v1/response")
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}

	sessionID, expiresAt, err := a.sessions.Create(requestKey, responseKey, a.guestIdle(), a.guestAbsolute(), now)
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}

	a.writeData(c, http.StatusOK, handshakeResponse{
		SessionID:              sessionID,
		ServerECDHPublicKey:    signutil.B64Encode(serverECDH.PublicKey().Bytes()),
		ServerSigningPublicKey: a.serverPubB64,
		ServerSigningKeyID:     a.cfg.Signing.KeyID,
		ServerNonce:            serverNonce,
		ExpiresAt:              expiresAt.UTC(),
	})
}

func deriveKey(shared, salt []byte, info string) ([]byte, error) {
	reader := hkdf.New(sha256.New, shared, salt, []byte(info))
	key := make([]byte, 32)
	_, err := io.ReadFull(reader, key)
	return key, err
}

var _ = ecdsa.PublicKey{}
