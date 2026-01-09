// PostgreSQL TokenStore implementation with encryption at rest.
//
// This implementation stores OAuth2 tokens in a PostgreSQL database with
// AES-256-GCM encryption for sensitive fields (access_token, refresh_token).
//
// Database Schema:
//
//	CREATE TABLE oura_tokens (
//	    user_id VARCHAR(255) PRIMARY KEY,
//	    access_token_encrypted BYTEA NOT NULL,
//	    token_type VARCHAR(50) NOT NULL,
//	    refresh_token_encrypted BYTEA NOT NULL,
//	    expiry TIMESTAMP WITH TIME ZONE NOT NULL,
//	    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
//	    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
//	);
//
//	CREATE INDEX idx_oura_tokens_expiry ON oura_tokens(expiry);
//
// Usage:
//
//	import (
//	    "database/sql"
//	    _ "github.com/lib/pq"
//	)
//
//	// Connect to database
//	db, err := sql.Open("postgres", "postgres://user:pass@localhost/dbname?sslmode=require")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Generate or load encryption key (must be 32 bytes for AES-256)
//	encryptionKey := []byte("your-32-byte-encryption-key-here")
//
//	// Create token store
//	store, err := NewPostgresTokenStore(db, encryptionKey)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Use with Oura SDK
//	cfg := &oura.Config{
//	    ClientID:     "your_client_id",
//	    ClientSecret: "your_client_secret",
//	    RedirectURI:  "http://localhost:3000/callback",
//	    TokenStore:   store,
//	}
//
// Security Considerations:
//   - Encryption key must be 32 bytes (AES-256)
//   - Store encryption key securely (e.g., AWS KMS, HashiCorp Vault, environment variable)
//   - Rotate encryption keys periodically
//   - Use SSL/TLS for database connections (sslmode=require)
//   - Limit database user permissions to only what's needed
//
// Characteristics:
//   - Thread-safe: Yes (database handles concurrent access)
//   - Persistent: Yes (survives application restarts)
//   - Encryption: Yes (AES-256-GCM for sensitive fields)
//   - Suitable for: Production, multi-instance deployments
//   - Scalability: Excellent (database-backed)
package token_storage

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/mbjacks/oura-sdk/oura"
)

// PostgresTokenStore stores OAuth2 tokens in PostgreSQL with encryption.
type PostgresTokenStore struct {
	db   *sql.DB
	gcm  cipher.AEAD
	key  []byte
}

// NewPostgresTokenStore creates a new PostgreSQL token store with encryption.
//
// Parameters:
//   - db: Database connection (must be already connected)
//   - encryptionKey: 32-byte encryption key for AES-256-GCM
//
// Returns an error if:
//   - Database connection is nil
//   - Encryption key is not 32 bytes
//   - Cipher initialization fails
//
// Example:
//
//	db, _ := sql.Open("postgres", "postgres://localhost/mydb")
//	key := []byte("12345678901234567890123456789012") // 32 bytes
//	store, err := NewPostgresTokenStore(db, key)
func NewPostgresTokenStore(db *sql.DB, encryptionKey []byte) (*PostgresTokenStore, error) {
	if db == nil {
		return nil, errors.New("database connection is required")
	}

	if len(encryptionKey) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes, got %d", len(encryptionKey))
	}

	// Create AES cipher
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM (Galois/Counter Mode) cipher mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	return &PostgresTokenStore{
		db:  db,
		gcm: gcm,
		key: encryptionKey,
	}, nil
}

// CreateTable creates the required database table if it doesn't exist.
//
// This is a helper method for initial setup. In production, you should
// use proper database migration tools (e.g., golang-migrate, Flyway).
//
// Example:
//
//	store, _ := NewPostgresTokenStore(db, key)
//	if err := store.CreateTable(context.Background()); err != nil {
//	    log.Fatal(err)
//	}
func (s *PostgresTokenStore) CreateTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS oura_tokens (
			user_id VARCHAR(255) PRIMARY KEY,
			access_token_encrypted BYTEA NOT NULL,
			token_type VARCHAR(50) NOT NULL,
			refresh_token_encrypted BYTEA NOT NULL,
			expiry TIMESTAMP WITH TIME ZONE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oura_tokens_expiry ON oura_tokens(expiry);
	`

	_, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// GetToken retrieves a token for a user from PostgreSQL.
//
// The token is decrypted before being returned.
// Returns ErrNoToken if no token exists for the user.
//
// Thread Safety:
//   - PostgreSQL handles concurrent access
//   - Read operations can execute in parallel
func (s *PostgresTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
	query := `
		SELECT access_token_encrypted, token_type, refresh_token_encrypted, expiry
		FROM oura_tokens
		WHERE user_id = $1
	`

	var accessTokenEnc, refreshTokenEnc []byte
	var tokenType string
	var expiry time.Time

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&accessTokenEnc,
		&tokenType,
		&refreshTokenEnc,
		&expiry,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNoToken
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query token: %w", err)
	}

	// Decrypt tokens
	accessToken, err := s.decrypt(accessTokenEnc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt access token: %w", err)
	}

	refreshToken, err := s.decrypt(refreshTokenEnc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt refresh token: %w", err)
	}

	return &oura.Token{
		AccessToken:  accessToken,
		TokenType:    tokenType,
		RefreshToken: refreshToken,
		Expiry:       expiry,
	}, nil
}

// SaveToken saves or updates a token for a user in PostgreSQL.
//
// The token is encrypted before being stored.
// Uses UPSERT (INSERT ... ON CONFLICT) for atomic operations.
//
// Thread Safety:
//   - PostgreSQL handles concurrent access
//   - UPSERT ensures atomicity
func (s *PostgresTokenStore) SaveToken(ctx context.Context, userID string, token *oura.Token) error {
	if token == nil {
		return ErrInvalidToken
	}

	// Encrypt sensitive fields
	accessTokenEnc, err := s.encrypt(token.AccessToken)
	if err != nil {
		return fmt.Errorf("failed to encrypt access token: %w", err)
	}

	refreshTokenEnc, err := s.encrypt(token.RefreshToken)
	if err != nil {
		return fmt.Errorf("failed to encrypt refresh token: %w", err)
	}

	// UPSERT query
	query := `
		INSERT INTO oura_tokens (
			user_id, access_token_encrypted, token_type, refresh_token_encrypted, expiry, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			access_token_encrypted = EXCLUDED.access_token_encrypted,
			token_type = EXCLUDED.token_type,
			refresh_token_encrypted = EXCLUDED.refresh_token_encrypted,
			expiry = EXCLUDED.expiry,
			updated_at = NOW()
	`

	_, err = s.db.ExecContext(ctx, query,
		userID,
		accessTokenEnc,
		token.TokenType,
		refreshTokenEnc,
		token.Expiry,
	)

	if err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}

	return nil
}

// DeleteToken removes a token for a user from PostgreSQL.
//
// Returns nil if no token exists (idempotent operation).
//
// Thread Safety:
//   - PostgreSQL handles concurrent access
//   - DELETE is an atomic operation
func (s *PostgresTokenStore) DeleteToken(ctx context.Context, userID string) error {
	query := `DELETE FROM oura_tokens WHERE user_id = $1`

	_, err := s.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	return nil
}

// CleanupExpiredTokens removes all expired tokens from the database.
//
// This is a maintenance operation that should be run periodically
// (e.g., via a cron job or background worker).
//
// Example:
//
//	// Run cleanup every hour
//	ticker := time.NewTicker(1 * time.Hour)
//	go func() {
//	    for range ticker.C {
//	        count, err := store.CleanupExpiredTokens(context.Background())
//	        if err != nil {
//	            log.Printf("Cleanup failed: %v", err)
//	        } else {
//	            log.Printf("Cleaned up %d expired tokens", count)
//	        }
//	    }
//	}()
func (s *PostgresTokenStore) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	query := `DELETE FROM oura_tokens WHERE expiry < NOW()`

	result, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return count, nil
}

// Count returns the total number of tokens stored in the database.
//
// Useful for monitoring and debugging.
func (s *PostgresTokenStore) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM oura_tokens`

	var count int64
	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count tokens: %w", err)
	}

	return count, nil
}

// encrypt encrypts plaintext using AES-256-GCM.
//
// The nonce is randomly generated and prepended to the ciphertext.
// Format: [nonce][ciphertext]
func (s *PostgresTokenStore) encrypt(plaintext string) ([]byte, error) {
	if plaintext == "" {
		return nil, errors.New("plaintext cannot be empty")
	}

	// Generate random nonce
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt and append to nonce
	ciphertext := s.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return ciphertext, nil
}

// decrypt decrypts ciphertext using AES-256-GCM.
//
// The nonce is expected to be prepended to the ciphertext.
// Format: [nonce][ciphertext]
func (s *PostgresTokenStore) decrypt(ciphertext []byte) (string, error) {
	if len(ciphertext) < s.gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}

	// Extract nonce and ciphertext
	nonceSize := s.gcm.NonceSize()
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Decrypt
	plaintext, err := s.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// GenerateEncryptionKey generates a random 32-byte encryption key.
//
// This is a helper function for generating keys. In production, you should
// use a proper key management system (KMS) like AWS KMS or HashiCorp Vault.
//
// Example:
//
//	key, err := GenerateEncryptionKey()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Store the key securely (e.g., environment variable, KMS)
//	fmt.Printf("Encryption key (base64): %s\n", base64.StdEncoding.EncodeToString(key))
func GenerateEncryptionKey() ([]byte, error) {
	key := make([]byte, 32) // AES-256 requires 32 bytes
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}
	return key, nil
}

// EncryptionKeyFromBase64 decodes a base64-encoded encryption key.
//
// This is useful for loading keys from environment variables or config files.
//
// Example:
//
//	keyBase64 := os.Getenv("OURA_ENCRYPTION_KEY")
//	key, err := EncryptionKeyFromBase64(keyBase64)
//	if err != nil {
//	    log.Fatal(err)
//	}
func EncryptionKeyFromBase64(keyBase64 string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(keyBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode key: %w", err)
	}

	if len(key) != 32 {
		return nil, fmt.Errorf("decoded key must be 32 bytes, got %d", len(key))
	}

	return key, nil
}
