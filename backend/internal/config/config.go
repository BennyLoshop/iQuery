package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Signing  SigningConfig  `yaml:"signing"`
	Admin    AdminConfig    `yaml:"admin"`
	Auth     AuthConfig     `yaml:"auth"`
}

type ServerConfig struct {
	Listen             string   `yaml:"listen"`
	Mode               string   `yaml:"mode"`
	PublicBaseURL      string   `yaml:"public_base_url"`
	TrustedProxies     []string `yaml:"trusted_proxies"`
	CORSAllowedOrigins []string `yaml:"cors_allowed_origins"`
	CookieSecure       *bool    `yaml:"cookie_secure"`
	IPHashSalt         string   `yaml:"ip_hash_salt"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type SigningConfig struct {
	PrivateKeyFile string `yaml:"private_key_file"`
	KeyID          string `yaml:"key_id"`
}

type AdminConfig struct {
	Users []UserConfig `yaml:"users"`
}

type UserConfig struct {
	Username     string `yaml:"username"`
	PasswordHash string `yaml:"password_hash"`
	Password     string `yaml:"password"`
}

type AuthConfig struct {
	GuestIdleMinutes   int `yaml:"guest_idle_minutes"`
	GuestAbsoluteHours int `yaml:"guest_absolute_hours"`
	AdminIdleMinutes   int `yaml:"admin_idle_minutes"`
	AdminAbsoluteHours int `yaml:"admin_absolute_hours"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	cfg.applyDefaults()
	expandSecret(&cfg.Server.IPHashSalt)
	expandSecret(&cfg.Server.PublicBaseURL)
	expandSecret(&cfg.Database.Path)
	expandSecret(&cfg.Signing.PrivateKeyFile)
	for i := range cfg.Admin.Users {
		cfg.Admin.Users[i].Username = strings.TrimSpace(cfg.Admin.Users[i].Username)
		expandSecret(&cfg.Admin.Users[i].PasswordHash)
		expandSecret(&cfg.Admin.Users[i].Password)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if strings.TrimSpace(c.Server.Listen) == "" {
		c.Server.Listen = ":8080"
	}
	if strings.TrimSpace(c.Server.Mode) == "" {
		c.Server.Mode = "release"
	}
	c.Server.Mode = strings.ToLower(strings.TrimSpace(c.Server.Mode))
	c.Server.PublicBaseURL = strings.TrimRight(strings.TrimSpace(c.Server.PublicBaseURL), "/")
	if strings.TrimSpace(c.Database.Path) == "" {
		c.Database.Path = "./data/iquery.db"
	}
	if strings.TrimSpace(c.Signing.PrivateKeyFile) == "" {
		c.Signing.PrivateKeyFile = "./data/signing_key.pem"
	}
	if strings.TrimSpace(c.Signing.KeyID) == "" {
		c.Signing.KeyID = "k1"
	}
	if c.Auth.GuestIdleMinutes <= 0 {
		c.Auth.GuestIdleMinutes = 120
	}
	if c.Auth.GuestAbsoluteHours <= 0 {
		c.Auth.GuestAbsoluteHours = 24
	}
	if c.Auth.AdminIdleMinutes <= 0 {
		c.Auth.AdminIdleMinutes = 480
	}
	if c.Auth.AdminAbsoluteHours <= 0 {
		c.Auth.AdminAbsoluteHours = 24
	}
}

func (c *Config) validate() error {
	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("server.mode 只支持 debug、release、test")
	}
	if c.Server.CookieSecure == nil {
		c.Server.CookieSecure = boolPtr(false)
	}
	origins := make([]string, 0, len(c.Server.CORSAllowedOrigins))
	seenOrigins := make(map[string]struct{}, len(c.Server.CORSAllowedOrigins))
	for i, raw := range c.Server.CORSAllowedOrigins {
		origin, err := NormalizeOrigin(raw)
		if err != nil {
			return fmt.Errorf("server.cors_allowed_origins[%d] 无效: %w", i, err)
		}
		if _, exists := seenOrigins[origin]; exists {
			continue
		}
		seenOrigins[origin] = struct{}{}
		origins = append(origins, origin)
	}
	c.Server.CORSAllowedOrigins = origins
	if len(c.Admin.Users) == 0 {
		return errors.New("admin.users 至少需要配置一个账号")
	}
	seen := make(map[string]struct{}, len(c.Admin.Users))
	for i := range c.Admin.Users {
		user := &c.Admin.Users[i]
		if user.Username == "" {
			return fmt.Errorf("admin.users[%d].username 不能为空", i)
		}
		if len([]rune(user.Username)) > 64 {
			return fmt.Errorf("admin.users[%d].username 过长", i)
		}
		key := strings.ToLower(user.Username)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("管理员用户名重复: %s", user.Username)
		}
		seen[key] = struct{}{}
		if user.PasswordHash != "" && user.Password != "" {
			return fmt.Errorf("管理员 %s 不能同时配置 password_hash 和 password", user.Username)
		}
		if user.PasswordHash == "" && user.Password == "" {
			return fmt.Errorf("管理员 %s 缺少密码配置", user.Username)
		}
		if user.PasswordHash != "" {
			if _, err := bcrypt.Cost([]byte(user.PasswordHash)); err != nil {
				return fmt.Errorf("管理员 %s 的 password_hash 不是有效的 bcrypt 哈希", user.Username)
			}
		}
	}
	return nil
}

func (a AuthConfig) GuestIdle() time.Duration {
	return time.Duration(a.GuestIdleMinutes) * time.Minute
}

func (a AuthConfig) GuestAbsolute() time.Duration {
	return time.Duration(a.GuestAbsoluteHours) * time.Hour
}

func (a AuthConfig) AdminIdle() time.Duration {
	return time.Duration(a.AdminIdleMinutes) * time.Minute
}

func (a AuthConfig) AdminAbsolute() time.Duration {
	return time.Duration(a.AdminAbsoluteHours) * time.Hour
}

func (s ServerConfig) SecureCookies() bool {
	return s.CookieSecure != nil && *s.CookieSecure
}

func (s ServerConfig) IsProduction() bool {
	return s.Mode == "release"
}

// expandSecret allows values such as ${IQ_ADMIN_PASSWORD_HASH} without running
// environment expansion over literal bcrypt hashes containing '$'.
func expandSecret(value *string) {
	v := strings.TrimSpace(*value)
	if strings.HasPrefix(v, "${") && strings.HasSuffix(v, "}") && strings.Count(v, "${") == 1 {
		*value = os.Getenv(v[2 : len(v)-1])
		return
	}
	*value = v
}

func boolPtr(v bool) *bool { return &v }

// NormalizeOrigin converts a configured frontend origin to the exact
// scheme://host[:port] form used by browser Origin headers.
func NormalizeOrigin(value string) (string, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", errors.New("来源不能为空")
	}
	if raw == "*" {
		return "", errors.New("不允许使用 *，请列出具体来源")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil {
		return "", errors.New("需要完整的 http:// 或 https:// 来源")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("只支持 http 或 https 来源")
	}
	if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("来源不能包含路径、query 或 fragment")
	}
	return scheme + "://" + strings.ToLower(parsed.Host), nil
}
