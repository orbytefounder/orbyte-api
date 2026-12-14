package internal

import (
 "crypto/hmac"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "os"
 "strings"
 "time"
)

type Claims struct {
 Username string
 Expiry time.Time
}

func getSecretKey() []byte {
 if secret := os.Getenv("ORBYTE_JWT_SECRET"); secret != "" {
  return []byte(secret)
 }
 return []byte("orbyte-dev-fallback-secret-change-in-prod")
}

func signPayload(payload string) string {
 mac := hmac.New(sha256.New, getSecretKey())
 mac.Write([]byte(payload))
 return hex.EncodeToString(mac.Sum(nil))
}

func GenerateToken(username string) (string, error) {
 if username == "" {
  return "", errors.New("username cannot be empty")
 }
 expiry := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
 payload := username + "." + expiry
 signature := signPayload(payload)
 return payload + "." + signature, nil
}

func ValidateToken(token string) (string, error) {
 parts := strings.Split(token, ".")
 if len(parts) != 3 {
  return "", errors.New("invalid security token format")
 }

 payload := parts[0] + "." + parts[1]
 expectedSig := signPayload(payload)
 if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
  return "", errors.New("token signature mismatch")
 }

 expiry, err := time.Parse(time.RFC3339, parts[1])
 if err != nil {
  return "", errors.New("invalid token expiry format")
 }
 if time.Now().UTC().After(expiry) {
  return "", errors.New("security token expired")
 }

 return parts[0], nil
}
