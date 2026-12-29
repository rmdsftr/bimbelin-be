package config

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net"
	"net/mail"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     Server
	DB         DB
	Redis      Redis
	Auth       Auth
	Google     Google
	Cloudflare Cloudflare
	AI         AI
	Email      Email
}

type Server struct {
	addr string
	Mode string

	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration

	TrustedProxies []netip.Prefix
	AllowedOrigins []string
}

type DB struct {
	Host     string
	Port     string
	User     string
	Name     string
	Password string
	SSLMode  string

	MaxConns        int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	ConnectTimeout  time.Duration
	QueryTimeout    time.Duration
}

type Redis struct {
	Host     string
	Port     int
	Password string
	TLS      bool
}

type Auth struct {
	JWTSecret    string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	CookieSecure bool
}

type Google struct {
	ClientID string
}

type Cloudflare struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
}

type Owner struct {
	Name     string
	Email    string
	Password string
}

type AI struct {
	APIKey    string
	Model     string
	MaxTokens int
}

type Email struct {
	APIKey      string
	From        string
	FrontendURL string
}

func Load() (Config, error) {
	if err := loadEnv(); err != nil {
		return Config{}, err
	}

	var l loader
	cfg := Config{
		Server: Server{
			addr: l.str("SERVER_ADDR", ":8080"),
			Mode: l.str("SERVER_MODE", "development"),

			ReadTimeout:       l.dur("SERVER_READ_TIMEOUT", 5*time.Second),
			ReadHeaderTimeout: l.dur("SERVER_READ_HEADER_TIMEOUT", 2*time.Second),
			WriteTimeout:      l.dur("SERVER_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:       l.dur("SERVER_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   l.dur("SERVER_SHUTDOWN_TIMEOUT", 10*time.Second),

			TrustedProxies: l.prefixes("TRUSTED_PROXIES"),
			AllowedOrigins: l.origins("CORS_ALLOWED_ORIGINS"),
		},
		DB: DB{
			Host:     l.str("DB_HOST", "localhost"),
			Port:     l.str("DB_PORT", "5432"),
			User:     l.required("DB_USER"),
			Password: l.required("DB_PASSWORD"),
			Name:     l.required("DB_NAME"),
			SSLMode:  l.str("DB_SSLMODE", "disable"),

			MaxConns:        l.num("DB_MAX_CONNS", 25),
			ConnMaxLifetime: l.dur("DB_CONN_MAX_LIFETIME", 5*time.Minute),
			ConnMaxIdleTime: l.dur("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
			ConnectTimeout:  l.dur("DB_CONNECT_TIMEOUT", 5*time.Second),
			QueryTimeout:    l.dur("DB_QUERY_TIMEOUT", 5*time.Second),
		},
		Redis: Redis{
			Host:     l.str("REDIS_HOST", ""),
			Port:     l.num("REDIS_PORT", 6379),
			Password: l.str("REDIS_PASSWORD", ""),
			TLS:      l.boolean("REDIS_TLS", false),
		},
		Auth: Auth{
			JWTSecret:    l.required("JWT_SECRET"),
			AccessTTL:    l.dur("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL:   l.dur("JWT_REFRESH_TTL", 7*24*time.Hour),
			CookieSecure: l.boolean("COOKIE_SECURE", true),
		},
		Google: Google{
			ClientID: l.required("GOOGLE_CLIENT_ID"),
		},
		Cloudflare: Cloudflare{
			AccountID:       l.required("R2_ACCOUNT_ID"),
			AccessKeyID:     l.required("R2_ACCESS_KEY_ID"),
			SecretAccessKey: l.required("R2_SECRET_ACCESS_KEY"),
			Bucket:          l.required("R2_BUCKET"),
		},
		AI: AI{
			APIKey:    l.required("GEMINI_API_KEY"),
			Model:     l.str("GEMINI_MODEL", "gemini-flash-latest"),
			MaxTokens: l.num("GEMINI_MAX_TOKENS", 16000),
		},
		Email: Email{
			APIKey:      l.required("RESEND_API_KEY"),
			From:        l.sender("EMAIL_FROM"),
			FrontendURL: l.origin("FRONTEND_URL"),
		},
	}

	if s := cfg.Auth.JWTSecret; s != "" && len(s) < 32 {
		l.errs = append(l.errs, fmt.Errorf("JWT_SECRET minimal 32 karakter, sekarang %d", len(s)))
	}

	if a := cfg.Auth; a.AccessTTL <= 0 || a.RefreshTTL <= a.AccessTTL {
		l.errs = append(l.errs, fmt.Errorf("JWT_ACCESS_TTL harus lebih dari 0 dan JWT_REFRESH_TTL harus lebih lama dari JWT_ACCESS_TTL"))
	}

	if cfg.AI.MaxTokens < 1 || cfg.AI.MaxTokens > math.MaxInt32 {
		l.errs = append(l.errs, fmt.Errorf("GEMINI_MAX_TOKENS harus antara 1 dan %d", math.MaxInt32))
	}

	if cfg.Server.Mode == "production" && !cfg.Auth.CookieSecure {
		l.errs = append(l.errs, fmt.Errorf("COOKIE_SECURE tidak boleh false saat SERVER_MODE=production"))
	}

	if err := l.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func LoadOwner() (Owner, error) {
	if err := loadEnv(); err != nil {
		return Owner{}, err
	}

	var l loader
	l.required("OWNER_PASSWORD")
	owner := Owner{
		Name:     l.str("OWNER_NAME", "Owner"),
		Email:    l.required("OWNER_EMAIL"),
		Password: os.Getenv("OWNER_PASSWORD"),
	}

	if err := l.err(); err != nil {
		return Owner{}, err
	}
	return owner, nil
}

func loadEnv() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("config gagal memuat env: %w", err)
	}
	return nil
}

func (s Server) Addr() string {
	return s.addr
}

func (db DB) DSN() string {
	q := url.Values{"sslmode": {db.SSLMode}, "timezone": {"Asia/Jakarta"}}
	if db.QueryTimeout > 0 {
		batas := (db.QueryTimeout + 2*time.Second).Milliseconds()
		q.Set("statement_timeout", strconv.FormatInt(batas, 10))
	}

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(db.User, db.Password),
		Host:     net.JoinHostPort(db.Host, db.Port),
		Path:     "/" + db.Name,
		RawQuery: q.Encode(),
	}
	return u.String()
}

type loader struct {
	errs []error
}

func (l *loader) required(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		l.errs = append(l.errs, fmt.Errorf("%s wajib diisi", key))
	}
	return v
}

func (l *loader) str(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func (l *loader) num(key string, def int) int {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harus berupa angka, dapat %q", key, s))
		return def
	}
	return v
}

func (l *loader) boolean(key string, def bool) bool {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harus berupa true atau false, dapat %q", key, s))
		return def
	}
	return v
}

func (l *loader) dur(key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harusnya berupa durasi, dapat %q", key, s))
		return def
	}
	return v
}

func (l *loader) prefixes(key string) []netip.Prefix {
	var list []netip.Prefix
	for s := range strings.SplitSeq(os.Getenv(key), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if ip, err := netip.ParseAddr(s); err == nil {
			ip = ip.Unmap().WithZone("")
			list = append(list, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			l.errs = append(l.errs, fmt.Errorf("%s harus berisi IP atau CIDR, dapat %q", key, s))
			continue
		}
		list = append(list, p.Masked())
	}
	return list
}

func (l *loader) origins(key string) []string {
	var list []string
	for s := range strings.SplitSeq(l.required(key), ",") {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		if !validOrigin(s) {
			l.errs = append(l.errs, fmt.Errorf("%s harus berisi origin seperti https://contoh.com tanpa garis miring di akhir, dapat %q", key, s))
			continue
		}
		list = append(list, s)
	}
	return list
}

func (l *loader) origin(key string) string {
	s := strings.ToLower(l.required(key))
	if s != "" && !validOrigin(s) {
		l.errs = append(l.errs, fmt.Errorf("%s harus berisi alamat seperti https://contoh.com tanpa garis miring di akhir, dapat %q", key, s))
	}
	return s
}

func (l *loader) sender(key string) string {
	s := l.required(key)
	if s == "" {
		return ""
	}
	if _, err := mail.ParseAddress(s); err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s harus berisi pengirim seperti Bimbel.in <noreply@contoh.com>, dapat %q", key, s))
	}
	return s
}

func validOrigin(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || strings.Contains(u.Host, "*") {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && s == u.Scheme+"://"+u.Host
}

func (l *loader) err() error {
	if len(l.errs) == 0 {
		return nil
	}
	return fmt.Errorf("error config : %w", errors.Join(l.errs...))
}
