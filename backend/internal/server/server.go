package server

import (
	"crypto/ecdsa"
	"crypto/rand"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"iquery/internal/config"
	"iquery/internal/ratelimit"
	"iquery/internal/session"
	"iquery/internal/signutil"
	"iquery/internal/webui"
)

const (
	maxBodyBytes    = 2 << 20
	signatureWindow = 5 * time.Minute
	nonceTTL        = 10 * time.Minute
	adminCookieName = "iquery_admin"
)

type App struct {
	cfg             *config.Config
	db              *gorm.DB
	signKey         *ecdsa.PrivateKey
	serverPubB64    string
	sessions        *session.Store
	handshakeReplay *session.ReplayCache
	limiter         *ratelimit.Limiter
	ipSalt          string
	webFS           fs.FS
	dummyHash       []byte
	allowedOrigins  map[string]struct{}
}

func NewApp(cfg *config.Config, db *gorm.DB) (*App, error) {
	signKey, err := signutil.LoadOrCreatePrivateKey(cfg.Signing.PrivateKeyFile)
	if err != nil {
		return nil, err
	}
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("iquery-dummy-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	pub, err := signutil.PublicKeyB64(&signKey.PublicKey)
	if err != nil {
		return nil, err
	}
	webFS, err := webui.Dist()
	if err != nil {
		return nil, fmt.Errorf("加载内嵌前端失败: %w", err)
	}

	ipSalt := strings.TrimSpace(cfg.Server.IPHashSalt)
	if ipSalt == "" {
		ipSalt, err = signutil.RandomToken(32)
		if err != nil {
			return nil, err
		}
	}

	app := &App{
		cfg:             cfg,
		db:              db,
		signKey:         signKey,
		serverPubB64:    pub,
		sessions:        session.NewStore(),
		handshakeReplay: session.NewReplayCache(),
		limiter:         ratelimit.New(),
		ipSalt:          ipSalt,
		webFS:           webFS,
		dummyHash:       dummyHash,
		allowedOrigins:  make(map[string]struct{}, len(cfg.Server.CORSAllowedOrigins)),
	}
	for _, origin := range cfg.Server.CORSAllowedOrigins {
		app.allowedOrigins[origin] = struct{}{}
	}
	return app, nil
}

func (a *App) Router() (*gin.Engine, error) {
	gin.SetMode(a.cfg.Server.Mode)
	r := gin.New()
	if err := r.SetTrustedProxies(a.cfg.Server.TrustedProxies); err != nil {
		return nil, fmt.Errorf("server.trusted_proxies 配置无效: %w", err)
	}
	r.HandleMethodNotAllowed = true
	r.Use(gin.Logger(), a.recoveryMiddleware(), a.securityHeadersMiddleware(), a.corsMiddleware())

	r.GET("/healthz", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.Use(a.apiSignatureMiddleware())

	api.POST("/handshake", a.handleHandshake)
	api.POST("/admin/session", a.handleLogin)

	admin := api.Group("/admin")
	admin.Use(a.requireAdminMiddleware())
	admin.DELETE("/session", a.handleLogout)
	admin.GET("/me", a.handleMe)
	admin.GET("/surveys", a.handleListSurveys)
	admin.POST("/surveys", a.handleCreateSurvey)
	admin.GET("/surveys/:id", a.handleGetSurvey)
	admin.PATCH("/surveys/:id", a.handleUpdateSurvey)
	admin.DELETE("/surveys/:id", a.handleDeleteSurvey)
	admin.POST("/surveys/:id/publish", a.handlePublishSurvey)
	admin.POST("/surveys/:id/close", a.handleCloseSurvey)
	admin.POST("/surveys/:id/reopen", a.handleReopenSurvey)
	admin.POST("/surveys/:id/duplicate", a.handleDuplicateSurvey)
	admin.GET("/surveys/:id/results/summary", a.handleResultsSummary)
	admin.GET("/surveys/:id/results/submissions", a.handleResultsSubmissions)
	admin.GET("/surveys/:id/results/submissions/:submissionId", a.handleResultsSubmissionDetail)
	admin.GET("/surveys/:id/export", a.handleExportCSV)

	public := api.Group("/public")
	public.GET("/surveys/:code", a.handlePublicSurvey)
	public.POST("/surveys/:code/submissions", a.handlePublicSubmit)

	r.NoMethod(a.handleNoMethod)
	r.NoRoute(a.handleNoRoute)
	return r, nil
}

func (a *App) adminIdle() time.Duration {
	return a.cfg.Auth.AdminIdle()
}

func (a *App) adminAbsolute() time.Duration {
	return a.cfg.Auth.AdminAbsolute()
}

func (a *App) guestIdle() time.Duration {
	return a.cfg.Auth.GuestIdle()
}

func (a *App) guestAbsolute() time.Duration {
	return a.cfg.Auth.GuestAbsolute()
}

func (a *App) LogStartup() {
	users := make([]string, 0, len(a.cfg.Admin.Users))
	for _, user := range a.cfg.Admin.Users {
		users = append(users, user.Username)
	}
	log.Printf("中育新问卷 已启动: listen=%s mode=%s users=%s", a.cfg.Server.Listen, a.cfg.Server.Mode, strings.Join(users, ","))
	log.Printf("服务端签名公钥 (base64url SPKI): %s", a.serverPubB64)
}

func randomRequestID() string {
	token, err := signutil.RandomToken(12)
	if err != nil {
		buf := make([]byte, 12)
		_, _ = rand.Read(buf)
		return signutil.B64Encode(buf)
	}
	return token
}

func (a *App) hashIP(ip string) string {
	return signutil.SHA256Hex([]byte(ip + "|" + a.ipSalt))
}
