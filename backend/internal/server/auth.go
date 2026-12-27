package server

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"iquery/internal/config"
	"iquery/internal/signutil"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type adminInfo struct {
	Username string `json:"username"`
}

func (a *App) handleLogin(c *gin.Context) {
	now := time.Now().UTC()
	clientIP := c.ClientIP()
	if !a.limiter.Allow("login-ip:"+clientIP, 30, time.Minute, now) {
		a.apiError(c, http.StatusTooManyRequests, "RATE_LIMITED", "登录尝试过于频繁，请稍后再试")
		return
	}
	var request loginRequest
	if !a.decodeBody(c, &request) {
		return
	}
	request.Username = strings.TrimSpace(request.Username)
	if !a.limiter.Allow("login-user:"+clientIP+":"+strings.ToLower(request.Username), 10, time.Minute, now) {
		a.apiError(c, http.StatusTooManyRequests, "RATE_LIMITED", "登录尝试过于频繁，请稍后再试")
		return
	}
	if request.Username == "" || request.Password == "" {
		a.apiError(c, http.StatusBadRequest, "INVALID_REQUEST", "请输入用户名和密码")
		return
	}

	user, ok := a.verifyCredentials(request.Username, request.Password)
	if !ok {
		a.apiError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "用户名或密码错误")
		return
	}
	view, ok := currentSession(c)
	if !ok {
		a.apiError(c, http.StatusUnauthorized, "SIGN_SESSION_INVALID", "签名会话已失效，请重试")
		return
	}
	proof, err := signutil.RandomToken(32)
	if err != nil {
		a.apiError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误，请稍后重试")
		return
	}
	if !a.sessions.SetAuth(view.ID, user.Username, signutil.SHA256([]byte(proof)), a.adminIdle(), a.adminAbsolute(), now) {
		a.apiError(c, http.StatusUnauthorized, "SIGN_SESSION_INVALID", "签名会话已失效，请重试")
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     adminCookieName,
		Value:    proof,
		Path:     "/api/v1/admin",
		Expires:  now.Add(a.adminAbsolute()),
		MaxAge:   int(a.adminAbsolute().Seconds()),
		HttpOnly: true,
		Secure:   a.cfg.Server.SecureCookies(),
		SameSite: http.SameSiteLaxMode,
	})
	a.writeData(c, http.StatusOK, adminInfo{Username: user.Username})
}

func (a *App) handleLogout(c *gin.Context) {
	view, ok := currentSession(c)
	if ok {
		a.sessions.Delete(view.ID)
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     adminCookieName,
		Value:    "",
		Path:     "/api/v1/admin",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.cfg.Server.SecureCookies(),
		SameSite: http.SameSiteLaxMode,
	})
	a.writeData(c, http.StatusOK, gin.H{"ok": true})
}

func (a *App) handleMe(c *gin.Context) {
	view, ok := currentSession(c)
	if !ok {
		a.apiError(c, http.StatusUnauthorized, "AUTH_REQUIRED", "请先登录管理端")
		return
	}
	a.writeData(c, http.StatusOK, adminInfo{Username: view.Username})
}

func (a *App) verifyCredentials(username, password string) (config.UserConfig, bool) {
	for _, user := range a.cfg.Admin.Users {
		if subtle.ConstantTimeCompare([]byte(user.Username), []byte(username)) != 1 {
			continue
		}
		if user.PasswordHash != "" {
			if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil {
				return user, true
			}
			return config.UserConfig{}, false
		}
		if subtle.ConstantTimeCompare([]byte(user.Password), []byte(password)) == 1 {
			return user, true
		}
		return config.UserConfig{}, false
	}
	_ = bcrypt.CompareHashAndPassword(a.dummyHash, []byte(password))
	return config.UserConfig{}, false
}
