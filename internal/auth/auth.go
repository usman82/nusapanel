package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"webpanel/internal/db"
)

type ctxKey string

const userCtxKey ctxKey = "auth_user"

// Precomputed dummy bcrypt hash to equalize login timing when username does not exist.
var dummyHash = func() string {
	b, _ := bcrypt.GenerateFromPassword([]byte("dummy-timing-guard"), bcrypt.DefaultCost)
	return string(b)
}()

type attemptBucket struct {
	count   int
	resetAt time.Time
}

type Manager struct {
	store    *db.Store
	mu       sync.Mutex
	attempts map[string]attemptBucket
}

func NewManager(store *db.Store) *Manager {
	return &Manager{
		store:    store,
		attempts: make(map[string]attemptBucket),
	}
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func DummyCheckPassword(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// AllowLoginAttempt limits login attempts to 10 per minute per IP with periodic eviction.
func (m *Manager) AllowLoginAttempt(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if len(m.attempts) > 1000 {
		for k, v := range m.attempts {
			if now.After(v.resetAt) {
				delete(m.attempts, k)
			}
		}
	}
	b, ok := m.attempts[ip]
	if !ok || now.After(b.resetAt) {
		m.attempts[ip] = attemptBucket{count: 1, resetAt: now.Add(time.Minute)}
		return true
	}
	if b.count >= 10 {
		return false
	}
	b.count++
	m.attempts[ip] = b
	return true
}

func (m *Manager) CreateSession(u *db.User) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	rawToken := hex.EncodeToString(buf)
	if err := m.store.SaveSession(HashToken(rawToken), u.ID, time.Now().Add(24*time.Hour)); err != nil {
		return "", err
	}
	return rawToken, nil
}

func (m *Manager) DeleteSession(rawToken string) {
	_ = m.store.DeleteSession(HashToken(rawToken))
}

func (m *Manager) GetUserFromRequest(r *http.Request) *db.User {
	token := ""
	if c, err := r.Cookie("panel_session"); err == nil {
		token = c.Value
	} else if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		token = strings.TrimPrefix(h, "Bearer ")
	}
	if token == "" {
		return nil
	}
	u, err := m.store.GetSessionUser(HashToken(token))
	if err != nil {
		return nil
	}
	return u
}

func (m *Manager) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := m.GetUserFromRequest(r)
		if u == nil {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userCtxKey, u)
		next(w, r.WithContext(ctx))
	}
}

func (m *Manager) RequirePerm(perm string, next http.HandlerFunc) http.HandlerFunc {
	return m.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := UserFromContext(r.Context())
		ok, err := m.store.HasPermission(u.Role, perm)
		if err != nil || !ok {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

func UserFromContext(ctx context.Context) *db.User {
	u, _ := ctx.Value(userCtxKey).(*db.User)
	return u
}
