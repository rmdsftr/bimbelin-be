package ratelimit

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"bimbelin/internal/platform/httpx"
)

const keyPrefix = "bimbelin:ratelimit:"

type Rule struct {
	Name   string
	Limit  int64
	Window time.Duration
}

type KeyFunc func(r *http.Request) string

type Quota struct {
	limiter *Limiter
	rule    Rule
}

func (l *Limiter) Quota(rule Rule) *Quota {
	return &Quota{limiter: l, rule: rule}
}

func (q *Quota) Take(ctx context.Context, key string) error {
	count, remaining := q.limiter.increment(ctx, q.key(key), q.rule.Window)
	if count <= q.rule.Limit {
		return nil
	}
	seconds := max(int(math.Ceil(remaining.Seconds())), 1)
	return httpx.TooManyRequests("Terlalu banyak permintaan, coba lagi dalam "+formatWait(seconds), time.Duration(seconds)*time.Second)
}

func (q *Quota) Release(ctx context.Context, key string) {
	q.limiter.decrement(ctx, q.key(key))
}

func (q *Quota) key(key string) string {
	return keyPrefix + q.rule.Name + ":" + key
}

func (l *Limiter) Limit(rule Rule, key KeyFunc) func(http.Handler) http.Handler {
	quota := l.Quota(rule)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := quota.Take(r.Context(), key(r)); err != nil {
				httpx.WriteError(w, r, err)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func formatWait(seconds int) string {
	if seconds <= 60 {
		return fmt.Sprintf("%d detik", seconds)
	}
	return fmt.Sprintf("%d menit", (seconds+59)/60)
}

func PerIP(trusted []netip.Prefix) KeyFunc {
	var warnOnce sync.Once

	return func(r *http.Request) string {
		remote, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		ip := remote.Addr().Unmap()

		forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
		if forwarded == "" {
			return ipKey(ip)
		}
		if !isTrusted(trusted, ip) {
			warnOnce.Do(func() {
				slog.Warn("X-Forwarded-For diabaikan karena pengirimnya tidak ada di TRUSTED_PROXIES", "ip", ip.String())
			})
			return ipKey(ip)
		}

		hops := strings.Split(forwarded, ",")
		for i := len(hops) - 1; i >= 0; i-- {
			hop, ok := parseIP(hops[i])
			if !ok {
				break
			}
			ip = hop
			if !isTrusted(trusted, ip) {
				break
			}
		}
		return ipKey(ip)
	}
}

func parseIP(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if ip, err := netip.ParseAddr(s); err == nil {
		return ip.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	return netip.Addr{}, false
}

func isTrusted(trusted []netip.Prefix, ip netip.Addr) bool {
	ip = ip.WithZone("")
	for _, p := range trusted {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func ipKey(ip netip.Addr) string {
	ip = ip.WithZone("")
	if ip.Is4() {
		return ip.String()
	}
	return netip.PrefixFrom(ip, 64).Masked().String()
}
