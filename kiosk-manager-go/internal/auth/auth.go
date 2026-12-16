package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var sessionKey []byte

func InitSessionKey() {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	sessionKey = b
}

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func ValidatePassword(username, pw string) error {
	if len(pw) < 12 {
		return fmt.Errorf("password must be at least 12 characters")
	}
	var upper, lower, num, sym bool
	for _, c := range pw {
		switch {
		case c >= 'A' && c <= 'Z':
			upper = true
		case c >= 'a' && c <= 'z':
			lower = true
		case c >= '0' && c <= '9':
			num = true
		default:
			sym = true
		}
	}
	if !upper || !lower || !num || !sym {
		return fmt.Errorf("password must include upper, lower, number, and symbol")
	}
	if strings.Contains(strings.ToLower(pw), strings.ToLower(username)) {
		return fmt.Errorf("password must not contain username")
	}
	// common weak passwords
	weak := []string{"password", "123456", "qwerty", "letmein", "admin", "welcome"}
	low := strings.ToLower(pw)
	for _, w := range weak {
		if strings.Contains(low, w) {
			return fmt.Errorf("password is too common")
		}
	}
	return nil
}

func CreateSession(w http.ResponseWriter, username string, remember bool) {
	var duration time.Duration
	if remember {
		duration = 6 * time.Hour
	} else {
		duration = 1 * time.Hour
	}
	exp := time.Now().Add(duration).Unix()
	payload := fmt.Sprintf("%s|%d", username, exp)
	mac := hmac.New(sha256.New, sessionKey)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	token := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig
	cookie := &http.Cookie{
		Name:     "km_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	if remember {
		cookie.Expires = time.Now().Add(duration)
		cookie.MaxAge = int(duration.Seconds())
	}
	http.SetCookie(w, cookie)
}

func UsernameFromRequest(r *http.Request) (string, bool) {
	c, err := r.Cookie("km_session")
	if err != nil {
		return "", false
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 {
		return "", false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	payload := string(payloadBytes)
	mac := hmac.New(sha256.New, sessionKey)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(parts[1])) {
		return "", false
	}
	fields := strings.SplitN(payload, "|", 2)
	if len(fields) != 2 {
		return "", false
	}
	exp, err := parseUnix(fields[1])
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	return fields[0], true
}

func parseUnix(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscan(s, &n)
	return n, err
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UsernameFromRequest(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func Logout(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "km_session",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
	})
}
