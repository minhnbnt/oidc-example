package middleware

import (
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
)

type Auth struct {
	Verifier *oidc.IDTokenVerifier
}

func NewAuth(provider *oidc.Provider) *Auth {
	verifier := provider.Verifier(&oidc.Config{ClientID: "oidc-example"})
	return &Auth{Verifier: verifier}
}

func (a *Auth) Optional() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := extractBearerToken(c.GetHeader("Authorization"))
		if raw == "" {
			c.Next()
			return
		}
		token, err := a.Verifier.Verify(c.Request.Context(), raw)
		if err != nil {
			c.Next()
			return
		}
		var claims map[string]any
		if err := token.Claims(&claims); err == nil {
			c.Set("claims", claims)
		}
		c.Next()
	}
}

func (a *Auth) Required() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := extractBearerToken(c.GetHeader("Authorization"))
		if raw == "" {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": "missing authorization header"},
			)
			return
		}
		token, err := a.Verifier.Verify(c.Request.Context(), raw)
		if err != nil {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": err.Error()},
			)
			return
		}
		var claims map[string]any
		if err := token.Claims(&claims); err == nil {
			c.Set("claims", claims)
		}
		c.Next()
	}
}

func extractBearerToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return parts[1]
}
