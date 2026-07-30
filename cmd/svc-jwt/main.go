package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"
)

type jwkKey struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	D   string `json:"d"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/svc-jwt <user-email>\n  or:  go run ./cmd/svc-jwt --list")
	}

	raw, err := os.ReadFile(".env")
	if err != nil {
		log.Fatalf("read .env: %v", err)
	}

	key := parseKeys(string(raw))

	token := signServiceToken(key)

	if os.Args[1] == "--list" {
		listUsers(token)
	} else {
		getUserByEmail(token, os.Args[1])
	}
}

func parseKeys(env string) jwkKey {
	line := findEnvLine(env, "GOTRUE_JWT_KEYS")
	if line == "" {
		log.Fatal("GOTRUE_JWT_KEYS not found in .env")
	}
	val := strings.TrimPrefix(line, "GOTRUE_JWT_KEYS=")
	val = strings.Trim(val, "'\"")

	var keys []jwkKey
	if err := json.Unmarshal([]byte(val), &keys); err != nil {
		log.Fatalf("parse JWK: %v", err)
	}
	if len(keys) == 0 {
		log.Fatal("no keys found")
	}
	return keys[0]
}

func findEnvLine(env, prefix string) string {
	for _, line := range strings.Split(env, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func b64dec(s string) []byte {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		log.Fatalf("base64 decode: %v", err)
	}
	return b
}

func b64enc(buf []byte) string {
	return base64.RawURLEncoding.EncodeToString(buf)
}

func signServiceToken(key jwkKey) string {
	x := new(big.Int).SetBytes(b64dec(key.X))
	y := new(big.Int).SetBytes(b64dec(key.Y))
	d := new(big.Int).SetBytes(b64dec(key.D))

	priv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     x,
			Y:     y,
		},
		D: d,
	}

	header := fmt.Sprintf(
		`{"alg":"ES256","kid":"%s","typ":"JWT"}`,
		key.Kid,
	)

	now := time.Now().Unix()
	claims := fmt.Sprintf(
		`{"iss":"http://localhost:9999","sub":"","aud":"oidc-example","role":"service_role","iat":%d,"exp":%d}`,
		now, now+3600,
	)

	h := b64enc([]byte(header))
	c := b64enc([]byte(claims))

	payload := h + "." + c

	hash := sha256.Sum256([]byte(payload))

	r, s, err := ecdsa.Sign(rand.Reader, priv, hash[:])
	if err != nil {
		log.Fatalf("sign: %v", err)
	}

	sig := b64enc(append(r.Bytes(), s.Bytes()...))

	token := payload + "." + sig

	fmt.Println("=== Service Account JWT ===")
	fmt.Println(token)
	fmt.Println()

	return token
}

func listUsers(token string) {
	req, _ := http.NewRequest("GET", "http://localhost:9999/admin/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("=== Admin List Users (HTTP %d) ===\n%s\n", resp.StatusCode, prettyJSON(body))
}

func getUserByEmail(token, query string) {
	path := "http://localhost:9999/admin/users"
	if strings.Contains(query, "@") {
		path += "?filter=" + query
	} else {
		path += "/" + query
	}
	req, _ := http.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("=== Admin Get User (HTTP %d) ===\n%s\n", resp.StatusCode, prettyJSON(body))
}

func prettyJSON(raw []byte) string {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
