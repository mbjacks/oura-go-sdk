# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-01-07

### Added

#### Core Features
- Complete OAuth2 implementation with PKCE support
- Automatic token refresh and management
- Pluggable token storage interface with reference implementations
- Built-in rate limiting with automatic handling
- Configurable retry logic with exponential backoff
- Concurrent request limiting
- Context-aware request handling
- Debug logging support

#### API Endpoints
- **Daily Data**: Activity, Readiness, Sleep, SpO2, Stress, Resilience, Cardiovascular Age
- **Time-Series**: Heart Rate (5-min resolution), HRV
- **Sessions**: Sleep Sessions, Rest Mode, Ring Configuration, Tags, Workouts
- **Enhanced Tags**: Full enhanced tag support
- **Personal Info**: User personal information
- **Webhooks**: Full webhook management (create, list, update, delete, renew)

#### Batch Operations
- `GetUserSnapshot`: Fetch all data types for a date concurrently
- `BatchGetDailySleepRanges`: Multi-range sleep data fetching
- `SyncHistoricalData`: Historical data synchronization with progress tracking

#### Webhook Support
- Signature verification (HMAC-SHA256)
- Payload parsing and validation
- `WebhookHandler` utility for easy webhook handling
- URL validation

#### Token Storage Implementations
- **MemoryTokenStore**: In-memory storage for development/testing
- **PostgresTokenStore**: PostgreSQL with AES-256-GCM encryption
- **RedisTokenStore**: Redis with automatic TTL-based expiration

#### Examples
- Complete OAuth2 server with web UI
- Webhook receiver with signature verification
- Concurrent data fetching patterns
- Token storage implementations with Docker setup
- Comprehensive documentation and README files

#### Documentation
- Complete API reference with all methods
- Architecture overview with diagrams
- Example code for all features
- Security best practices
- Migration guides for token storage
- Performance benchmarks

### Security
- AES-256-GCM encryption for PostgreSQL token storage
- HMAC-SHA256 webhook signature verification
- Constant-time signature comparison
- PKCE support for OAuth2
- TLS configuration examples
- Secure token handling with 10-second expiry buffer

### Performance
- Concurrent request limiting (default: 10)
- Automatic rate limiting
- Connection pooling support
- Efficient batch operations
- Worker pool pattern for parallel requests
- Context-aware cancellation

### Developer Experience
- Type-safe API with full struct definitions
- Clear error messages and types
- Comprehensive examples
- Docker configurations for testing
- Test helpers and utilities
- Progress callbacks for long operations

## [Unreleased]

### Planned Features
- Response caching layer
- Circuit breaker pattern
- Metrics and instrumentation
- Additional storage backends (DynamoDB, MongoDB)
- GraphQL-style data fetching
- Streaming support for real-time data

---

## Version History

- **1.0.0** (2025-01-07) - Initial release

[1.0.0]: https://github.com/mbjacks/oura-sdk/releases/tag/v1.0.0
[Unreleased]: https://github.com/mbjacks/oura-sdk/compare/v1.0.0...HEAD
