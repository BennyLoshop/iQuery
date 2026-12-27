package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"iquery/internal/protocol"
	"iquery/internal/session"
	"iquery/internal/signutil"
)

const (
	ctxSignKey      = "iquery.sign"
	ctxSession      = "iquery.session"
	ctxBody         = "iquery.body"
	ctxRequestNonce = "iquery.requestNonce"
	ctxRequestID    = "iquery.requestID"
)

var errBodyTooLarge = errors.New("request body too large")

type signContext struct {
	Alg     string
	HMACKey []byte
}

type successEnvelope struct {
	Data any `json:"data"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error     errorBody `json:"error"`
	RequestID string    `json:"requestId"`
}

func (a *App) setServerSignContext(c *gin.Context) {
	c.Set(ctxSignKey, signContext{Alg: protocol.AlgServerECDSA})
}

func (a *App) setSessionSignContext(c *gin.Context, view session.View) {
	c.Set(ctxSignKey, signContext{Alg: protocol.AlgSessionHMAC, HMACKey: append([]byte(nil), view.RespKey...)})
}

func ensureRequestID(c *gin.Context) string {
	if id := c.GetString(ctxRequestID); id != "" {
		return id
	}
	id := randomRequestID()
	c.Set(ctxRequestID, id)
	return id
}

func readLimitedBody(r *http.Request, limit int64) ([]byte, error) {
	if r.Body == nil {
		return []byte{}, nil
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errBodyTooLarge
	}
	return body, nil
}

func (a *App) writeSigned(c *gin.Context, status int, contentType string, body []byte, extra http.Header) {
	requestID := ensureRequestID(c)
	ctx, ok := c.Get(ctxSignKey)
	signCtx, _ := ctx.(signContext)
	if !ok || signCtx.Alg == "" {
		signCtx = signContext{Alg: protocol.AlgServerECDSA}
	}
	if signCtx.Alg == protocol.AlgSessionHMAC && len(signCtx.HMACKey) == 0 {
		signCtx = signContext{Alg: protocol.AlgServerECDSA}
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	nonce, err := signutil.RandomToken(16)
	if err != nil {
		nonce = requestID + "-" + timestamp
	}
	requestNonce := c.GetString(ctxRequestNonce)
	canonical := protocol.ResponseCanonical(signCtx.Alg, status, timestamp, nonce, requestNonce, signutil.SHA256Hex(body))

	var signature []byte
	if signCtx.Alg == protocol.AlgSessionHMAC {
		signature = signutil.HMACSign(signCtx.HMACKey, []byte(canonical))
	} else {
		signature, err = signutil.ECDSASignRaw(a.signKey, []byte(canonical))
		if err != nil {
			log.Printf("签名响应失败 requestId=%s: %v", requestID, err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
	}

	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Request-Id", requestID)
	c.Header("X-IQ-Alg", signCtx.Alg)
	c.Header("X-IQ-Response-Timestamp", timestamp)
	c.Header("X-IQ-Response-Nonce", nonce)
	c.Header("X-IQ-Response-Signature", signutil.B64Encode(signature))
	if signCtx.Alg == protocol.AlgServerECDSA {
		c.Header("X-IQ-Server-Key", a.serverPubB64)
	}
	for key, values := range extra {
		for _, value := range values {
			c.Header(key, value)
		}
	}
	c.Writer.WriteHeader(status)
	_, _ = c.Writer.Write(body)
}

func (a *App) writeJSON(c *gin.Context, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("序列化响应失败: %v", err)
		body = []byte(`{"error":{"code":"INTERNAL_ERROR","message":"服务器内部错误，请稍后重试"},"requestId":""}`)
		status = http.StatusInternalServerError
	}
	a.writeSigned(c, status, "application/json; charset=utf-8", body, nil)
}

func (a *App) writeData(c *gin.Context, status int, data any) {
	a.writeJSON(c, status, successEnvelope{Data: data})
}

func (a *App) apiError(c *gin.Context, status int, code, message string) {
	requestID := ensureRequestID(c)
	a.writeJSON(c, status, errorEnvelope{
		Error:     errorBody{Code: code, Message: message},
		RequestID: requestID,
	})
}

func (a *App) decodeBody(c *gin.Context, dst any) bool {
	body, _ := c.Get(ctxBody)
	raw, _ := body.([]byte)
	if len(strings.TrimSpace(string(raw))) == 0 {
		a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "请求内容不能为空")
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "请求内容格式不正确")
		return false
	}
	return true
}

func isValidNonce(value string) bool {
	if len(value) < 16 || len(value) > 96 {
		return false
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func currentSession(c *gin.Context) (session.View, bool) {
	value, ok := c.Get(ctxSession)
	if !ok {
		return session.View{}, false
	}
	view, ok := value.(session.View)
	return view, ok
}
