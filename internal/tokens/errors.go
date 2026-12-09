package tokens

// Error is a token error.
type Error uint8

const (
	// ErrInvalidUsername is returned when the username doesn't match ^[A-Za-z0-9._-]{1,64}$.
	ErrInvalidUsername Error = iota + 1
	// ErrInvalidDeviceName is returned when the device name doesn't match
	// ^[A-Za-z0-9._' -]{1,64}$.
	ErrInvalidDeviceName
	// ErrMissingToken is returned when no token was sent.
	ErrMissingToken
	// ErrUnknownToken is returned when no stored token has the token's hash.
	ErrUnknownToken
	// ErrTokenNotFound is returned when no stored token has the id.
	ErrTokenNotFound
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrInvalidUsername:
		return "invalid username"
	case ErrInvalidDeviceName:
		return "invalid device name"
	case ErrMissingToken:
		return "missing token"
	case ErrUnknownToken:
		return "unknown token"
	case ErrTokenNotFound:
		return "token not found"
	default:
		return "unknown error"
	}
}
