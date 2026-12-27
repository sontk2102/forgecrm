package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"forgecrm/internal/shared/kernel"
)

// Claims carried by the access token. Tenant and role travel in the token so
// every request is scoped without a session lookup; expiry bounds the risk.
type Claims struct {
	Subject   string      `json:"sub"`
	TenantID  string      `json:"tenant_id"`
	Email     string      `json:"email"`
	FullName  string      `json:"name"`
	Role      kernel.Role `json:"role"`
	Territory string      `json:"territory,omitempty"`
	Issuer    string      `json:"iss"`
	IssuedAt  int64       `json:"iat"`
	ExpiresAt int64       `json:"exp"`
}

func (c Claims) Actor() kernel.Actor {
	return kernel.Actor{
		UserID: c.Subject, TenantID: c.TenantID, Email: c.Email,
		FullName: c.FullName, Role: c.Role, Territory: c.Territory,
	}
}

// TokenService issues and verifies HMAC-SHA256 JWTs.
type TokenService struct {
	secret []byte
	issuer string
	ttl    time.Duration
	clock  kernel.Clock
}

func NewTokenService(secret, issuer string, ttl time.Duration, clock kernel.Clock) *TokenService {
	return &TokenService{secret: []byte(secret), issuer: issuer, ttl: ttl, clock: clock}
}

func (s *TokenService) Issue(actor kernel.Actor) (string, error) {
	now := s.clock.Now()
	claims := Claims{
		Subject: actor.UserID, TenantID: actor.TenantID, Email: actor.Email,
		FullName: actor.FullName, Role: actor.Role, Territory: actor.Territory,
		Issuer: s.issuer, IssuedAt: now.Unix(), ExpiresAt: now.Add(s.ttl).Unix(),
	}
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signingInput := b64(headerJSON) + "." + b64(claimsJSON)
	return signingInput + "." + b64(s.sign(signingInput)), nil
}

func (s *TokenService) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, fmt.Errorf("malformed token")
	}
	signingInput := parts[0] + "." + parts[1]
	expected := s.sign(signingInput)
	given, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expected, given) {
		return Claims{}, fmt.Errorf("invalid signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, fmt.Errorf("invalid payload encoding")
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, fmt.Errorf("invalid payload: %w", err)
	}
	if claims.Issuer != s.issuer {
		return Claims{}, fmt.Errorf("invalid issuer")
	}
	if s.clock.Now().Unix() >= claims.ExpiresAt {
		return Claims{}, fmt.Errorf("token expired")
	}
	if !claims.Role.Valid() || claims.Subject == "" || claims.TenantID == "" {
		return Claims{}, fmt.Errorf("invalid claims")
	}
	return claims, nil
}

func (s *TokenService) sign(input string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(input))
	return mac.Sum(nil)
}

func b64(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }
