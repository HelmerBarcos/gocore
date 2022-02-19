package constants

import "time"

const (
	HealthPath = "/health"
	UsersPath  = "/users"
)

const CoreTimeFormat = time.RFC1123

const (
	Active        = "active"
	Inactive      = "inactive"
	Locked        = "locked"
	Closed        = "closed"
	Created       = "created"
	Accepted      = "accepted"
	Rejected      = "rejected"
	Paid          = "paid"
	Pending       = "pending"
	Confirmed     = "confirmed"
	Cancelled     = "cancelled"
	Succeeded     = "succeeded"
	Male          = "male"
	Female        = "female"
	Other         = "other"
	PasswordReset = "password_reset"
)

const (
	IDParam = "id"
)

const (
	ReqJWTKey    = "JWTKey"
	ReqClaimsKey = "ClaimsKey"
	ReqAPIKey    = "APIKey"
)

const (
	AuthorizationHeader            = "Authorization"
	AuthorizationAccessTokenHeader = "Authorization-Access-Token"
	AuthorizationRefresTokenHeader = "Authorization-Refresh-Token"
	AcceptLanguageHeader           = "Accept-Language"

	APIKeyHeader      = "X-API-Key"
	ContentTypeHeader = "Content-Type"
)

const (
	ApplicationJSONContentType = "application/json; charset=utf-8"
	TextPlainContentType       = "text/plain; charset=utf-8"
	TextHTMLContentType        = "text/html; charset=utf-8"

	// ... add more
)

const (
	DOMAIN_ENV        = "DOMAIN"
	HTTP_PORT_ENV     = "HTTP_PORT"
	HTTPS_PORT_ENV    = "HTTPS_PORT"
	HTTPS_ENABLED_ENV = "HTTPS_ENABLED"

	APP_NAME_ENV        = "APP_NAME"
	APP_MODE_ENV        = "APP_MODE"
	AUTH_JWT_SECRET_ENV = "AUTH_JWT_SECRET"
)
