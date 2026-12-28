package stats

// Error is a stats query error.
type Error uint8

const (
	// ErrInvalidRange is returned when from isn't before to.
	ErrInvalidRange Error = iota + 1
	// ErrInvalidLimit is returned when the limit isn't between 1 and 100.
	ErrInvalidLimit
	// ErrInvalidOrderBy is returned when orderBy isn't one of the values the query takes.
	ErrInvalidOrderBy
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrInvalidRange:
		return "invalid range"
	case ErrInvalidLimit:
		return "invalid limit"
	case ErrInvalidOrderBy:
		return "invalid order by"
	default:
		return "unknown error"
	}
}
