package router

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	codes "medilingo/backend/common/errors"
	"medilingo/backend/common/response"
)

const sessionCookie = "__Host-medilingo-session"
const sessionDuration = 7 * 24 * time.Hour

type sharedLogin struct {
	hash    []byte
	key     []byte
	reserve func(context.Context, string, []byte) (func() error, error)
	now     func() time.Time
}

func newSharedLogin(reserve func(context.Context, string, []byte) (func() error, error)) sharedLogin {
	hash := []byte(strings.TrimSpace(os.Getenv("AUTH_PASSWORD_HASH")))
	key, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(os.Getenv("AUTH_SESSION_KEY")))
	cost, hashErr := bcrypt.Cost(hash)
	if err != nil || len(key) < 32 || hashErr != nil || cost < 12 || cost > 14 {
		return sharedLogin{now: time.Now}
	}
	// Rotating the shared password also invalidates previously issued cookies.
	signer := hmac.New(sha256.New, key)
	signer.Write([]byte("medilingo-session-v1:"))
	signer.Write(hash)
	return sharedLogin{hash: hash, key: signer.Sum(nil), reserve: reserve, now: time.Now}
}

func (a sharedLogin) sign(payload string) []byte {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func (a sharedLogin) issue() string {
	var nonce [24]byte
	rand.Read(nonce[:])
	payload := fmt.Sprintf("%d.%s", a.now().Add(sessionDuration).Unix(), base64.RawURLEncoding.EncodeToString(nonce[:]))
	return payload + "." + base64.RawURLEncoding.EncodeToString(a.sign(payload))
}

func (a sharedLogin) valid(value string) bool {
	if len(a.key) == 0 || len(value) > 128 {
		return false
	}
	payload, signature, ok := strings.Cut(value, ".")
	if !ok {
		return false
	}
	nonce, signature, ok := strings.Cut(signature, ".")
	if !ok || len(nonce) != 32 {
		return false
	}
	expires, err := strconv.ParseInt(payload, 10, 64)
	now := a.now()
	if err != nil || expires <= now.Unix() || expires > now.Add(sessionDuration).Unix() {
		return false
	}
	mac, err := base64.RawURLEncoding.Strict().DecodeString(signature)
	return err == nil && hmac.Equal(a.sign(payload+"."+nonce), mac)
}

func authError(c *gin.Context, status int, message string) {
	c.Header("Cache-Control", "no-store")
	c.AbortWithStatusJSON(status, response.CreateResponse(codes.ERROR, gin.H{"message": message}))
}

func (a sharedLogin) requireSession(c *gin.Context) {
	value, _ := c.Cookie(sessionCookie)
	if !a.valid(value) {
		authError(c, http.StatusUnauthorized, "로그인이 필요합니다.")
	}
}

func (a sharedLogin) login(c *gin.Context) {
	if len(a.key) == 0 || a.reserve == nil {
		authError(c, http.StatusServiceUnavailable, "로그인 설정을 확인해 주세요.")
		return
	}
	clientIP := net.ParseIP(c.GetHeader("X-MediLingo-Client-IP"))
	if clientIP == nil {
		authError(c, http.StatusForbidden, "로그인 요청을 확인할 수 없습니다.")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	if err := c.Request.ParseForm(); err != nil {
		authError(c, http.StatusBadRequest, "로그인 요청 형식이 올바르지 않습니다.")
		return
	}
	password := c.Request.PostForm.Get("password")
	if len(password) == 0 || len(password) > 72 {
		authError(c, http.StatusBadRequest, "비밀번호를 확인해 주세요.")
		return
	}
	refund, err := a.reserve(c.Request.Context(), clientIP.String(), a.key)
	if errors.Is(err, errLoginLimited) {
		authError(c, http.StatusTooManyRequests, "로그인 시도가 너무 많습니다. 잠시 후 다시 시도해 주세요.")
		return
	}
	if err != nil {
		authError(c, http.StatusServiceUnavailable, "잠시 후 다시 시도해 주세요.")
		return
	}
	if bcrypt.CompareHashAndPassword(a.hash, []byte(password)) != nil {
		authError(c, http.StatusUnauthorized, "비밀번호를 확인해 주세요.")
		return
	}
	if err := refund(); err != nil {
		authError(c, http.StatusServiceUnavailable, "잠시 후 다시 시도해 주세요.")
		return
	}
	setSession(c, a.issue(), int(sessionDuration.Seconds()))
}

func setSession(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: sessionCookie, Value: value, Path: "/",
		MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	c.Header("Cache-Control", "no-store")
	c.Status(http.StatusNoContent)
}
