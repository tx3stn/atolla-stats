package config

// Error is a config error.
type Error uint8

const (
	// ErrInvalidLogLevel is returned when ATOLLA_STATS_LOG_LEVEL isn't a slog level name.
	ErrInvalidLogLevel Error = iota
	// ErrInvalidAdminToken is returned when ATOLLA_STATS_ADMIN_TOKEN is unset or shorter than 32
	// characters.
	ErrInvalidAdminToken
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrInvalidLogLevel:
		return "invalid ATOLLA_STATS_LOG_LEVEL"
	case ErrInvalidAdminToken:
		return "ATOLLA_STATS_ADMIN_TOKEN must be at least 32 characters"
	default:
		return "unknown error"
	}
}
