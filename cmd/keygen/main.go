package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type jwk struct {
	Kty    string   `json:"kty"`
	Crv    string   `json:"crv"`
	X      string   `json:"x"`
	Y      string   `json:"y"`
	D      string   `json:"d,omitempty"`
	Kid    string   `json:"kid"`
	Alg    string   `json:"alg"`
	Use    string   `json:"use"`
	KeyOps []string `json:"key_ops"`
}

func b64(buf []byte) string {
	return base64.RawURLEncoding.EncodeToString(buf)
}

func main() {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	pub, err := key.PublicKey.Bytes()
	if err != nil {
		log.Fatal(err)
	}
	x := pub[1:33]
	y := pub[33:65]
	d, err := key.Bytes()
	if err != nil {
		log.Fatal(err)
	}

	kid := fmt.Sprintf("%x", sha256.Sum256(append(x, y...)))[:16]

	full := jwk{
		Kty: "EC", Crv: "P-256",
		X: b64(x), Y: b64(y), D: b64(d),
		Kid: kid, Alg: "ES256", Use: "sig",
		KeyOps: []string{"sign", "verify"},
	}

	pubJWK := jwk{
		Kty: "EC", Crv: "P-256",
		X: b64(x), Y: b64(y),
		Kid: kid, Alg: "ES256", Use: "sig",
		KeyOps: []string{"verify"},
	}

	keysJSON, _ := json.Marshal([]jwk{full})
	pubJSON, _ := json.Marshal(pubJWK)

	now := time.Now().Format("2006-01-02 15:04:05.000000")

	out := fmt.Sprintf("# Generated %s\n", now)
	out += fmt.Sprintf("GOTRUE_JWT_KEYS='%s'\n", string(keysJSON))
	out += "GOTRUE_JWT_VALID_METHODS=ES256\n"
	out += fmt.Sprintf("\n# Public JWK (kid=%s)\n", kid)
	out += fmt.Sprintf("# %s\n", string(pubJSON))

	if err := os.WriteFile(".env.gotrue-es256", []byte(out), 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Print(out)
}

