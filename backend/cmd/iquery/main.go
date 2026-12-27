package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"

	"iquery/internal/config"
	"iquery/internal/server"
	"iquery/internal/signutil"
	"iquery/internal/store"
)

func main() {
	args := os.Args[1:]
	command := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command = args[0]
		args = args[1:]
	}
	switch command {
	case "serve":
		runServe(args)
	case "hash-password":
		runHashPassword()
	case "public-key":
		runPublicKey(args)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", command)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "中育新问卷（iQuery）服务")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "用法:")
	fmt.Fprintln(os.Stderr, "  iquery serve [-config configs/config.yaml] [-p port]")
	fmt.Fprintln(os.Stderr, "  iquery hash-password")
	fmt.Fprintln(os.Stderr, "  iquery public-key [-config configs/config.yaml]")
}

func defaultConfigPath() string {
	if value := strings.TrimSpace(os.Getenv("IQUERY_CONFIG")); value != "" {
		return value
	}
	return "configs/config.yaml"
}

func runServe(args []string) {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := flags.String("config", defaultConfigPath(), "配置文件路径")
	var port string
	flags.StringVar(&port, "p", "", "覆盖配置中的监听端口（1-65535），保留原监听主机")
	flags.StringVar(&port, "port", "", "同 -p")
	_ = flags.Parse(args)

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	listenAddress, err := applyPortOverride(cfg.Server.Listen, port)
	if err != nil {
		log.Fatalf("端口参数无效: %v", err)
	}
	cfg.Server.Listen = listenAddress
	for _, user := range cfg.Admin.Users {
		if user.Password != "" {
			log.Printf("警告: 管理员 %s 使用了明文 password，建议改用 password_hash", user.Username)
		}
	}
	db, err := store.Open(cfg.Database.Path)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err == nil {
		defer sqlDB.Close()
	}
	app, err := server.NewApp(cfg, db)
	if err != nil {
		log.Fatalf("初始化应用失败: %v", err)
	}
	router, err := app.Router()
	if err != nil {
		log.Fatalf("初始化路由失败: %v", err)
	}
	app.LogStartup()

	httpServer := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("关闭 HTTP 服务失败: %v", err)
		}
	}()

	log.Printf("监听地址: %s", cfg.Server.Listen)
	if cfg.Server.PublicBaseURL != "" {
		log.Printf("公开访问地址: %s", cfg.Server.PublicBaseURL)
	}
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("HTTP 服务异常退出: %v", err)
	}
	log.Printf("中育新问卷 已停止")
}

func applyPortOverride(listen, port string) (string, error) {
	port = strings.TrimSpace(port)
	if port == "" {
		return listen, nil
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf("无效端口 %q，必须是 1 到 65535 之间的整数", port)
	}
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return "", fmt.Errorf("无法从 server.listen=%q 解析监听主机: %w", listen, err)
	}
	return net.JoinHostPort(host, strconv.Itoa(number)), nil
}

func runHashPassword() {
	var password string
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "请输入管理员密码（输入不会显示）: ")
		first, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			log.Fatalf("读取密码失败: %v", err)
		}
		fmt.Fprint(os.Stderr, "请再次输入密码: ")
		second, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			log.Fatalf("读取密码失败: %v", err)
		}
		if !bytes.Equal(first, second) {
			log.Fatalf("两次输入的密码不一致")
		}
		password = string(first)
	} else {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			log.Fatalf("读取密码失败: %v", err)
		}
		password = strings.TrimRight(string(data), "\r\n")
	}
	if password == "" {
		log.Fatalf("密码不能为空")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("生成密码哈希失败: %v", err)
	}
	fmt.Println(string(hash))
}

func runPublicKey(args []string) {
	flags := flag.NewFlagSet("public-key", flag.ExitOnError)
	configPath := flags.String("config", defaultConfigPath(), "配置文件路径")
	_ = flags.Parse(args)
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	key, err := signutil.LoadOrCreatePrivateKey(cfg.Signing.PrivateKeyFile)
	if err != nil {
		log.Fatalf("加载签名私钥失败: %v", err)
	}
	publicKey, err := signutil.PublicKeyB64(&key.PublicKey)
	if err != nil {
		log.Fatalf("导出签名公钥失败: %v", err)
	}
	fmt.Printf("key_id=%s\n", cfg.Signing.KeyID)
	fmt.Printf("public_key_base64url=%s\n", publicKey)
}
