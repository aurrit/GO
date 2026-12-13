package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

type contextKey string

const userIDKey contextKey = "userID"

var sessionSecret []byte

func SetSessionSecret(secret string) {
	sessionSecret = []byte(secret)
}

func signedSessionCookie(sessionID string) string {
	mac := hmac.New(sha256.New, sessionSecret)
	_, _ = mac.Write([]byte(sessionID))
	signature := hex.EncodeToString(mac.Sum(nil))
	return sessionID + "." + signature
}

func verifiedSessionID(value string) (string, bool) {
	sessionID, signature, ok := strings.Cut(value, ".")
	if !ok || sessionID == "" || len(sessionSecret) == 0 {
		return "", false
	}
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, sessionSecret)
	_, _ = mac.Write([]byte(sessionID))
	return sessionID, hmac.Equal(provided, mac.Sum(nil))
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		sessionID, valid := verifiedSessionID(c.Value)
		if !valid {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := sessionRepo.GetUserID(sessionID)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

func currentUserID(r *http.Request) int {
	id, _ := r.Context().Value(userIDKey).(int)
	return id
}
