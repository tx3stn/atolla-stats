package config

// Error is a config error.
type Error uint8

const (
	// ErrInvalidLogLevel is returned when ATOLLA_STATS_LOG_LEVEL isn't a slog level name.
	ErrInvalidLogLevel Error = iota + 1
	// ErrInvalidAdminToken is returned when ATOLLA_STATS_ADMIN_TOKEN is unset or shorter than
	// minAdminTokenLength.
	ErrInvalidAdminToken
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrInvalidLogLevel:
		return "invalid ATOLLA_STATS_LOG_LEVEL"
	case ErrInvalidAdminToken:
		return "invalid ATOLLA_STATS_ADMIN_TOKEN"
	default:
		return "unknown error"
	}
}
