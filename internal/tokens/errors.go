package tokens

// Error is a token error.
type Error uint8

const (
	// ErrInvalidUsername is returned when the lowercased username doesn't match
	// ^[a-z0-9._-]{1,64}$.
	ErrInvalidUsername Error = iota
	// ErrInvalidDeviceName is returned when the device name doesn't match
	// ^[A-Za-z0-9._' -]{1,64}$.
	ErrInvalidDeviceName
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrInvalidUsername:
		return "invalid username"
	case ErrInvalidDeviceName:
		return "invalid device name"
	default:
		return "unknown error"
	}
}
