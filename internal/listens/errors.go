package listens

// Error is a rule a batch or a listen broke. The messages are ListenBrainz's.
type Error uint8

const (
	// ErrNoListens is returned when the payload is empty.
	ErrNoListens Error = iota + 1
	// ErrTooManyListens is returned when the payload has more than 1000 listens.
	ErrTooManyListens
	// ErrListensTooLarge is returned when the body is bigger than 10240 bytes for each listen
	// in the payload.
	ErrListensTooLarge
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
	// ErrTooManyTags is returned when tags has more than 50 items.
	ErrTooManyTags
	// ErrTagTooLong is returned when a tag is longer than 64 characters.
	ErrTagTooLong
	// ErrDurationAndDurationMs is returned when both duration and duration_ms are sent.
	ErrDurationAndDurationMs
	// ErrDurationInvalid is returned when duration isn't positive.
	ErrDurationInvalid
	// ErrDurationTooLarge is returned when duration is over 24 days.
	ErrDurationTooLarge
	// ErrDurationMsInvalid is returned when duration_ms isn't positive.
	ErrDurationMsInvalid
	// ErrDurationMsTooLarge is returned when duration_ms is over 24 days.
	ErrDurationMsTooLarge
	// ErrDurationPlayedAndDurationPlayedMs is returned when both duration_played and
	// duration_played_ms are sent.
	ErrDurationPlayedAndDurationPlayedMs
	// ErrDurationPlayedInvalid is returned when duration_played isn't positive.
	ErrDurationPlayedInvalid
	// ErrDurationPlayedTooLarge is returned when duration_played is over 24 days.
	ErrDurationPlayedTooLarge
	// ErrDurationPlayedMsInvalid is returned when duration_played_ms isn't positive.
	ErrDurationPlayedMsInvalid
	// ErrDurationPlayedMsTooLarge is returned when duration_played_ms is over 24 days.
	ErrDurationPlayedMsTooLarge
	// ErrReleaseMBIDInvalid is returned when release_mbid isn't a UUID.
	ErrReleaseMBIDInvalid
	// ErrRecordingMBIDInvalid is returned when recording_mbid isn't a UUID.
	ErrRecordingMBIDInvalid
	// ErrReleaseGroupMBIDInvalid is returned when release_group_mbid isn't a UUID.
	ErrReleaseGroupMBIDInvalid
	// ErrTrackMBIDInvalid is returned when track_mbid isn't a UUID.
	ErrTrackMBIDInvalid
	// ErrArtistMBIDsInvalid is returned when an artist_mbids entry isn't a UUID.
	ErrArtistMBIDsInvalid
	// ErrWorkMBIDsInvalid is returned when a work_mbids entry isn't a UUID.
	ErrWorkMBIDsInvalid
	// ErrMediaServerInvalid is returned when media_server isn't jellyfin or opensubsonic.
	ErrMediaServerInvalid
)

// Error is the error message string.
//
//nolint:cyclop,funlen,gocyclo // one case per ListenBrainz message
func (e Error) Error() string {
	switch e {
	case ErrNoListens:
		return "JSON document does not contain any listens"
	case ErrTooManyListens:
		return "Too many listens. You may not submit more than 1000 listens at once."
	case ErrListensTooLarge:
		return "JSON document is too large. Each listens may not be larger than 10240 bytes."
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
	case ErrTooManyTags:
		return "JSON document may not contain more than 50 items in " +
			"track_metadata.additional_info.tags."
	case ErrTagTooLong:
		return "JSON document may not contain track_metadata.additional_info.tags " +
			"longer than 64 characters."
	case ErrDurationAndDurationMs:
		return "JSON document should not contain both duration and duration_ms."
	case ErrDurationInvalid:
		return "Value for duration is invalid, should be a positive integer."
	case ErrDurationTooLarge:
		return "Value for duration is too large, max permitted value is 2073600"
	case ErrDurationMsInvalid:
		return "Value for duration_ms is invalid, should be a positive integer."
	case ErrDurationMsTooLarge:
		return "Value for duration_ms is too large, max permitted value is 2073600000"
	case ErrDurationPlayedAndDurationPlayedMs:
		return "JSON document should not contain both duration_played and duration_played_ms."
	case ErrDurationPlayedInvalid:
		return "Value for duration_played is invalid, should be a positive integer."
	case ErrDurationPlayedTooLarge:
		return "Value for duration_played is too large, max permitted value is 2073600"
	case ErrDurationPlayedMsInvalid:
		return "Value for duration_played_ms is invalid, should be a positive integer."
	case ErrDurationPlayedMsTooLarge:
		return "Value for duration_played_ms is too large, max permitted value is 2073600000"
	case ErrReleaseMBIDInvalid:
		return "release_mbid MBID format invalid."
	case ErrRecordingMBIDInvalid:
		return "recording_mbid MBID format invalid."
	case ErrReleaseGroupMBIDInvalid:
		return "release_group_mbid MBID format invalid."
	case ErrTrackMBIDInvalid:
		return "track_mbid MBID format invalid."
	case ErrArtistMBIDsInvalid:
		return "artist_mbids MBID format invalid."
	case ErrWorkMBIDsInvalid:
		return "work_mbids MBID format invalid."
	case ErrMediaServerInvalid:
		return "Value for media_server is invalid, should be jellyfin or opensubsonic."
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
