package constants

import "time"

// Shared with every service that verifies sorting-hat tokens (e.g. pensieve).
const (
	JWT_Issuer  = "Diagon Alley Cabin"
	JWT_Subject = "Sorting Hat"

	JWT_TokenType_Access  = "access"
	JWT_TokenType_Refresh = "refresh"

	JWT_AccessTokenTTL  = time.Hour
	JWT_RefreshTokenTTL = 30 * 24 * time.Hour
)
