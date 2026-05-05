package middlewares

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

const (
	StateCookieName = "oauth_state"
	AuthCookieName  = "pf_auth"
	StateExpiry     = 10 * time.Minute
	AuthExpiry      = 7 * 24 * time.Hour
)

// CookieEncryptor handles cookie encryption/decryption
type CookieEncryptor struct {
	key []byte
}

// NewCookieEncryptor creates a new cookie encryptor with a 32-byte key
func NewCookieEncryptor(secret string) *CookieEncryptor {
	// Create a 32-byte key from the secret using SHA-256
	hash := sha256.Sum256([]byte(secret))
	return &CookieEncryptor{
		key: hash[:],
	}
}

// Encrypt encrypts the plaintext and returns base64 encoded ciphertext
func (e *CookieEncryptor) Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	// Create GCM mode
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Create nonce
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Encrypt and append nonce
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)

	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts the base64 encoded ciphertext and returns plaintext
func (e *CookieEncryptor) Decrypt(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// OAuthState represents the OAuth state structure
type OAuthState struct {
	State     string    `json:"state"`
	Timestamp time.Time `json:"timestamp"`
}

// GenerateState generates a random state string for OAuth
func GenerateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SetStateCookie sets an encrypted OAuth state cookie
// sameSite: "Lax" (default for same-origin) or "None" (required for cross-origin, e.g. Vercel+ngrok)
func SetStateCookie(c *fiber.Ctx, state string, encryptor *CookieEncryptor, sameSite string) error {
	if sameSite == "" {
		sameSite = "Lax"
	}
	encrypted, err := encryptor.Encrypt(state)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     StateCookieName,
		Value:    encrypted,
		Path:     "/",
		MaxAge:   int(StateExpiry.Seconds()),
		HTTPOnly: true,
		Secure:   true,
		SameSite: sameSite,
	})

	return nil
}

// GetStateCookie retrieves and decrypts the OAuth state cookie
func GetStateCookie(c *fiber.Ctx, encryptor *CookieEncryptor) (string, error) {
	encrypted := c.Cookies(StateCookieName)
	if encrypted == "" {
		return "", errors.New("state cookie not found")
	}

	state, err := encryptor.Decrypt(encrypted)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt state: %w", err)
	}

	return state, nil
}

// ClearStateCookie removes the OAuth state cookie
func ClearStateCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     StateCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Lax",
	})
}

// SetAuthCookie sets an encrypted authentication JWT cookie
// sameSite: "Lax" (default) or "None" (required for cross-origin deployments)
func SetAuthCookie(c *fiber.Ctx, token string, encryptor *CookieEncryptor, sameSite string) error {
	if sameSite == "" {
		sameSite = "Lax"
	}
	encrypted, err := encryptor.Encrypt(token)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     AuthCookieName,
		Value:    encrypted,
		Path:     "/",
		MaxAge:   int(AuthExpiry.Seconds()),
		HTTPOnly: true,
		Secure:   true,
		SameSite: sameSite,
	})

	return nil
}

// GetAuthCookie retrieves and decrypts the authentication cookie
func GetAuthCookie(c *fiber.Ctx, encryptor *CookieEncryptor) (string, error) {
	encrypted := c.Cookies(AuthCookieName)
	if encrypted == "" {
		return "", errors.New("auth cookie not found")
	}

	token, err := encryptor.Decrypt(encrypted)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt auth token: %w", err)
	}

	return token, nil
}

// ClearAuthCookie removes the authentication cookie
func ClearAuthCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     AuthCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
	})
}

// JWTClaims represents the JWT claims structure
type JWTClaims struct {
	UserID   string `json:"user_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Provider string `json:"provider"`
	jwt.RegisteredClaims
}

// GenerateJWT generates a new JWT token
func GenerateJWT(userID, email, name, role, provider, jwtSecret, jwtIssuer string, expiration time.Duration) (string, error) {
	claims := JWTClaims{
		UserID:   userID,
		Email:    email,
		Name:     name,
		Role:     role,
		Provider: provider,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    jwtIssuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// ValidateJWT validates and parses a JWT token
func ValidateJWT(tokenString, jwtSecret string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// OptionalAuthMiddleware extracts user info from cookie or header without requiring authentication
func OptionalAuthMiddleware(jwtSecret string, encryptor *CookieEncryptor) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tokenString string

		// Try to get token from cookie first
		encrypted := c.Cookies(AuthCookieName)
		log.Printf("[OptionalAuth] path=%s cookie_len=%d origin=%s", c.Path(), len(encrypted), c.Get("Origin"))
		if encrypted != "" {
			if decrypted, err := encryptor.Decrypt(encrypted); err == nil {
				tokenString = decrypted
				log.Printf("[OptionalAuth] cookie decrypted OK, jwt_len=%d", len(tokenString))
			} else {
				log.Printf("[OptionalAuth] cookie decrypt FAILED: %v", err)
			}
		} else {
			log.Printf("[OptionalAuth] no cookie found, all_cookies: %s", c.Get("Cookie"))
		}

		// If no cookie, try Authorization header
		if tokenString == "" {
			auth := c.Get("Authorization")
			if len(auth) > 7 && auth[:7] == "Bearer " {
				tokenString = auth[7:]
			}
		}

		// If token exists, validate and set user context
		if tokenString != "" {
			if claims, err := ValidateJWT(tokenString, jwtSecret); err == nil {
				c.Locals("user", claims)
				c.Locals("user_id", claims.UserID)
				log.Printf("[OptionalAuth] JWT valid — user_id=%s email=%s", claims.UserID, claims.Email)
			} else {
				log.Printf("[OptionalAuth] JWT invalid: %v", err)
			}
		}

		return c.Next()
	}
}

// RequiredAuthMiddleware requires authentication via cookie or header
func RequiredAuthMiddleware(jwtSecret string, encryptor *CookieEncryptor) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tokenString string

		// Try to get token from cookie first
		encrypted := c.Cookies(AuthCookieName)
		log.Printf("[RequiredAuth] path=%s cookie_len=%d origin=%s", c.Path(), len(encrypted), c.Get("Origin"))
		if encrypted != "" {
			if decrypted, err := encryptor.Decrypt(encrypted); err == nil {
				tokenString = decrypted
			}
		}

		// If no cookie, try Authorization header
		if tokenString == "" {
			auth := c.Get("Authorization")
			if len(auth) > 7 && auth[:7] == "Bearer " {
				tokenString = auth[7:]
			}
		}

		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "Unauthorized",
				"message": "Missing authentication token",
			})
		}

		claims, err := ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "Unauthorized",
				"message": "Invalid or expired token",
			})
		}

        c.Locals("user", claims) 
        c.Locals("user_id", claims.UserID)
		return c.Next()
	}
}
