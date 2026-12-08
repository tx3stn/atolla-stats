package listens

// Error is a rule a batch or a listen broke. The messages are ListenBrainz's.
type Error uint8

const (
	// ErrNoListens is returned when the payload is empty.
	ErrNoListens Error = iota + 1
	// ErrTooManyListens is returned when the payload has more than 1000 listens.
	ErrTooManyListens
	// ErrInvalidListenType is returned when listen_type isn't single, playing_now or import.
	ErrInvalidListenType
	// ErrMoreThanOneListen is returned when a single or playing_now payload has more than one
	// listen.
	ErrMoreThanOneListen
	// ErrListenedAtMissing is returned when a single or import listen has no listened_at.
	ErrListenedAtMissing
	// ErrListenedAtNotAllowed is returned when a playing_now listen has a listened_at.
	ErrListenedAtNotAllowed
	// ErrListenedAtTooHigh is returned when listened_at is an hour or more ahead of the
	// server's clock.
	ErrListenedAtTooHigh
	// ErrListenedAtTooLow is returned when listened_at is before 2002-10-01 00:00:00 UTC.
	ErrListenedAtTooLow
	// ErrTrackNameEmpty is returned when track_name is empty once trimmed.
	ErrTrackNameEmpty
	// ErrArtistNameEmpty is returned when artist_name is empty once trimmed.
	ErrArtistNameEmpty
)

// Error is the error message string.
func (e Error) Error() string {
	switch e {
	case ErrNoListens:
		return "JSON document does not contain any listens"
	case ErrTooManyListens:
		return "Too many listens. You may not submit more than 1000 listens at once."
	case ErrInvalidListenType:
		return "JSON document requires a valid listen_type key."
	case ErrMoreThanOneListen:
		return "JSON document contains more than listen for a single/playing_now. " +
			"It should contain only one."
	case ErrListenedAtMissing:
		return "JSON document must contain the key listened_at at the top level."
	case ErrListenedAtNotAllowed:
		return "JSON document must not contain listened_at while submitting playing_now."
	case ErrListenedAtTooHigh:
		return "Value for key listened_at is too high."
	case ErrListenedAtTooLow:
		return "Value for key listened_at is too low. listened_at timestamp should be " +
			"greater than 1033410600 (2002-10-01 00:00:00 UTC)."
	case ErrTrackNameEmpty:
		return "field track_metadata.track_name is empty."
	case ErrArtistNameEmpty:
		return "field track_metadata.artist_name is empty."
	default:
		return "unknown error"
	}
}

// ListenError is a rule broken by the listen at Index in the batch.
type ListenError struct {
	Index int
	Err   error
}

func (e ListenError) Error() string {
	return e.Err.Error()
}

func (e ListenError) Unwrap() error {
	return e.Err
}
