package server

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

func (a *App) handleNoMethod(c *gin.Context) {
	if isAPIPath(c.Request.URL.Path) {
		c.Set(ctxRequestID, randomRequestID())
		a.apiError(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不受支持")
		return
	}
	c.AbortWithStatus(http.StatusMethodNotAllowed)
}

func (a *App) handleNoRoute(c *gin.Context) {
	requestPath := c.Request.URL.Path
	if isAPIPath(requestPath) {
		c.Set(ctxRequestID, randomRequestID())
		a.apiError(c, http.StatusNotFound, "NOT_FOUND", "接口不存在")
		return
	}
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if requestPath == "/" {
		a.serveIndex(c)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	if name == "" {
		a.serveIndex(c)
		return
	}
	info, err := fs.Stat(a.webFS, name)
	if err == nil && !info.IsDir() {
		isAsset := strings.HasPrefix(name, "assets/")
		if isAsset {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "public, max-age=3600")
		}
		if contentType := mime.TypeByExtension(path.Ext(name)); contentType != "" {
			c.Header("Content-Type", contentType)
		}
		http.FileServer(http.FS(a.webFS)).ServeHTTP(c.Writer, c.Request)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	a.serveIndex(c)
}

func (a *App) serveIndex(c *gin.Context) {
	data, err := fs.ReadFile(a.webFS, "index.html")
	if err != nil {
		c.String(http.StatusNotFound, "前端尚未构建，请在 frontend 目录执行 pnpm build。")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}
