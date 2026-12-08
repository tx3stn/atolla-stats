// Package listens validates and stores listens submitted in ListenBrainz's format.
package listens

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// ListenType is the kind of batch, as ListenBrainz defines it.
type ListenType string

// The listen types ListenBrainz accepts.
const (
	TypeSingle     ListenType = "single"
	TypePlayingNow ListenType = "playing_now"
	TypeImport     ListenType = "import"
)

// ArtistKind is where an artist id stored for a listen came from.
type ArtistKind string

// The artist id sources: media_server_artist_ids, media_server_album_artist_ids and
// artist_mbids.
const (
	ArtistKindMediaServer      ArtistKind = "media_server"
	ArtistKindMediaServerAlbum ArtistKind = "media_server_album"
	ArtistKindMusicBrainz      ArtistKind = "musicbrainz"
)

const (
	maxListensPerRequest = 1000
	// minListenedAt is 2002-10-01 00:00:00 UTC, ListenBrainz's LISTEN_MINIMUM_TS.
	minListenedAt = 1033430400
	// maxListenedAtSkew is ListenBrainz's API_LISTENED_AT_ALLOWED_SKEW, in seconds.
	maxListenedAtSkew = 60 * 60
	maxTags           = 50
	maxTagLength      = 64
	// maxDurationSeconds is 24 days, ListenBrainz's MAX_DURATION_LIMIT.
	maxDurationSeconds    = 24 * 24 * 60 * 60
	millisecondsPerSecond = 1000
	maxDurationMs         = maxDurationSeconds * millisecondsPerSecond
	uuidHexDigits         = 32
	// nameSeparator is U+241F SYMBOL FOR UNIT SEPARATOR. It keeps "a b" + "c" apart from
	// "a" + "b c" in a dedupe key.
	nameSeparator = "␟"
)

// Listen is a submitted listen. An empty string or list means the key wasn't sent, and so
// does a nil pointer.
type Listen struct {
	ListenedAt  *int64
	ArtistName  string
	TrackName   string
	ReleaseName string

	Duration         *int64
	DurationMs       *int64
	DurationPlayed   *int64
	DurationPlayedMs *int64

	RecordingMBID    string
	ReleaseMBID      string
	ReleaseGroupMBID string
	TrackMBID        string
	ArtistMBIDs      []string
	WorkMBIDs        []string
	Tags             []string

	SubmissionClient        string
	SubmissionClientVersion string

	MediaServer               *string
	MediaServerID             string
	MediaServerItemID         string
	MediaServerAlbumID        string
	MediaServerPlaylistID     string
	MediaServerArtistIDs      []string
	MediaServerAlbumArtistIDs []string

	// AdditionalInfo is the whole additional_info object as JSON, or nil if it wasn't sent.
	AdditionalInfo []byte
}

// Record is a validated listen, ready to store. An empty string or a zero duration means
// the key wasn't sent.
type Record struct {
	ListenedAt  int64
	ArtistName  string
	TrackName   string
	ReleaseName string

	DurationMs       int64
	DurationPlayedMs int64

	RecordingMBID    string
	ReleaseMBID      string
	ReleaseGroupMBID string

	SubmissionClient        string
	SubmissionClientVersion string

	MediaServer           string
	MediaServerID         string
	MediaServerItemID     string
	MediaServerAlbumID    string
	MediaServerPlaylistID string

	Artists        []Artist
	Tags           []string
	AdditionalInfo []byte
	DedupeKey      string
}

// Artist is an artist id stored for a listen.
type Artist struct {
	Kind ArtistKind
	ID   string
}

// Repository stores listens.
type Repository interface {
	// StoreListens stores the records in one transaction, skipping any that duplicate a
	// stored listen.
	StoreListens(ctx context.Context, userID, tokenID int64, records []Record) error
}

// Service validates and stores listens.
type Service struct {
	repo Repository
}

// NewService returns a Service that stores listens in repo.
func NewService(repo Repository) Service {
	return Service{repo: repo}
}

// Submit validates every listen, then stores them all, or none if any listen is invalid.
// playing_now listens are validated but not stored.
func (s Service) Submit(
	ctx context.Context,
	userID, tokenID int64,
	listenType ListenType,
	listens []Listen,
) error {
	if err := validateBatch(listenType, len(listens)); err != nil {
		return err
	}

	now := time.Now().Unix()
	records := make([]Record, 0, len(listens))

	for i, listen := range listens {
		record, err := validate(listen, listenType, now)
		if err != nil {
			return ListenError{Index: i, Err: err}
		}

		records = append(records, record)
	}

	if listenType == TypePlayingNow {
		return nil
	}

	if err := s.repo.StoreListens(ctx, userID, tokenID, records); err != nil {
		return fmt.Errorf("storing listens: %w", err)
	}

	return nil
}

func validateBatch(listenType ListenType, count int) error {
	switch {
	case count == 0:
		return ErrNoListens
	case count > maxListensPerRequest:
		return ErrTooManyListens
	case listenType != TypeSingle && listenType != TypePlayingNow && listenType != TypeImport:
		return ErrInvalidListenType
	case listenType != TypeImport && count > 1:
		return ErrMoreThanOneListen
	}

	return nil
}

// validate applies ListenBrainz's rules in its order, then ours.
func validate(listen Listen, listenType ListenType, now int64) (Record, error) {
	if err := validateListenedAt(listen.ListenedAt, listenType, now); err != nil {
		return Record{}, err
	}

	record := Record{
		ArtistName:              strings.TrimSpace(listen.ArtistName),
		TrackName:               strings.TrimSpace(listen.TrackName),
		ReleaseName:             strings.TrimSpace(listen.ReleaseName),
		DurationMs:              milliseconds(listen.Duration, listen.DurationMs),
		DurationPlayedMs:        milliseconds(listen.DurationPlayed, listen.DurationPlayedMs),
		RecordingMBID:           listen.RecordingMBID,
		ReleaseMBID:             listen.ReleaseMBID,
		ReleaseGroupMBID:        listen.ReleaseGroupMBID,
		SubmissionClient:        listen.SubmissionClient,
		SubmissionClientVersion: listen.SubmissionClientVersion,
		MediaServerID:           listen.MediaServerID,
		MediaServerItemID:       listen.MediaServerItemID,
		MediaServerAlbumID:      listen.MediaServerAlbumID,
		MediaServerPlaylistID:   listen.MediaServerPlaylistID,
		Artists:                 artists(listen),
		Tags:                    listen.Tags,
		AdditionalInfo:          listen.AdditionalInfo,
	}

	if listen.ListenedAt != nil {
		record.ListenedAt = *listen.ListenedAt
	}

	if listen.MediaServer != nil {
		record.MediaServer = *listen.MediaServer
	}

	switch {
	case record.TrackName == "":
		return Record{}, ErrTrackNameEmpty
	case record.ArtistName == "":
		return Record{}, ErrArtistNameEmpty
	}

	if err := validateTags(listen.Tags); err != nil {
		return Record{}, err
	}

	if err := validateDurations(listen); err != nil {
		return Record{}, err
	}

	if err := validateMBIDs(listen); err != nil {
		return Record{}, err
	}

	if listen.MediaServer != nil && record.MediaServer != "jellyfin" &&
		record.MediaServer != "opensubsonic" {
		return Record{}, ErrMediaServerInvalid
	}

	record.DedupeKey = dedupeKey(record)

	return record, nil
}

func validateListenedAt(listenedAt *int64, listenType ListenType, now int64) error {
	if listenType == TypePlayingNow {
		if listenedAt != nil {
			return ErrListenedAtNotAllowed
		}

		return nil
	}

	switch {
	case listenedAt == nil:
		return ErrListenedAtMissing
	case *listenedAt >= now+maxListenedAtSkew:
		return ErrListenedAtTooHigh
	case *listenedAt < minListenedAt:
		return ErrListenedAtTooLow
	}

	return nil
}

func validateTags(tags []string) error {
	if len(tags) > maxTags {
		return ErrTooManyTags
	}

	for _, tag := range tags {
		// Counted in characters, as Python's len does.
		if utf8.RuneCountInString(tag) > maxTagLength {
			return ErrTagTooLong
		}
	}

	return nil
}

func validateDurations(listen Listen) error {
	if listen.Duration != nil && listen.DurationMs != nil {
		return ErrDurationAndDurationMs
	}

	if err := validateDuration(
		listen.Duration, maxDurationSeconds, ErrDurationInvalid, ErrDurationTooLarge,
	); err != nil {
		return err
	}

	if err := validateDuration(
		listen.DurationMs, maxDurationMs, ErrDurationMsInvalid, ErrDurationMsTooLarge,
	); err != nil {
		return err
	}

	if listen.DurationPlayed != nil && listen.DurationPlayedMs != nil {
		return ErrDurationPlayedAndDurationPlayedMs
	}

	if err := validateDuration(
		listen.DurationPlayed,
		maxDurationSeconds,
		ErrDurationPlayedInvalid,
		ErrDurationPlayedTooLarge,
	); err != nil {
		return err
	}

	return validateDuration(
		listen.DurationPlayedMs,
		maxDurationMs,
		ErrDurationPlayedMsInvalid,
		ErrDurationPlayedMsTooLarge,
	)
}

func validateDuration(duration *int64, maxValue int64, errInvalid, errTooLarge Error) error {
	switch {
	case duration == nil:
		return nil
	case *duration <= 0:
		return errInvalid
	case *duration > maxValue:
		return errTooLarge
	}

	return nil
}

func validateMBIDs(listen Listen) error {
	for _, mbid := range []struct {
		value string
		err   Error
	}{
		{listen.ReleaseMBID, ErrReleaseMBIDInvalid},
		{listen.RecordingMBID, ErrRecordingMBIDInvalid},
		{listen.ReleaseGroupMBID, ErrReleaseGroupMBIDInvalid},
		{listen.TrackMBID, ErrTrackMBIDInvalid},
	} {
		if mbid.value != "" && !isUUID(mbid.value) {
			return mbid.err
		}
	}

	for _, mbids := range []struct {
		values []string
		err    Error
	}{
		{listen.ArtistMBIDs, ErrArtistMBIDsInvalid},
		{listen.WorkMBIDs, ErrWorkMBIDsInvalid},
	} {
		for _, mbid := range mbids.values {
			if mbid != "" && !isUUID(mbid) {
				return mbids.err
			}
		}
	}

	return nil
}

// isUUID checks a string the way ListenBrainz does, with Python's uuid.UUID: "urn:" and
// "uuid:" are removed, braces trimmed and hyphens removed, leaving 32 hex digits.
func isUUID(s string) bool {
	s = strings.ReplaceAll(s, "urn:", "")
	s = strings.ReplaceAll(s, "uuid:", "")
	s = strings.Trim(s, "{}")
	s = strings.ReplaceAll(s, "-", "")

	if len(s) != uuidHexDigits {
		return false
	}

	_, err := hex.DecodeString(s)

	return err == nil
}

// milliseconds returns the duration in milliseconds from whichever form was sent, or 0.
func milliseconds(seconds, ms *int64) int64 {
	switch {
	case ms != nil:
		return *ms
	case seconds != nil:
		return *seconds * millisecondsPerSecond
	}

	return 0
}

// artists returns the listen's artist ids, dropping empty ones.
func artists(listen Listen) []Artist {
	var found []Artist

	for _, source := range []struct {
		kind ArtistKind
		ids  []string
	}{
		{ArtistKindMediaServer, listen.MediaServerArtistIDs},
		{ArtistKindMediaServerAlbum, listen.MediaServerAlbumArtistIDs},
		{ArtistKindMusicBrainz, listen.ArtistMBIDs},
	} {
		for _, id := range source.ids {
			if id != "" {
				found = append(found, Artist{Kind: source.kind, ID: id})
			}
		}
	}

	return found
}

// dedupeKey identifies a listen among a user's listens at the same listened_at, using the
// best identity it has: media server ids, then the recording MBID, then names.
func dedupeKey(record Record) string {
	switch {
	case record.MediaServerID != "" && record.MediaServerItemID != "":
		return "ms:" + record.MediaServerID + ":" + record.MediaServerItemID
	case record.RecordingMBID != "":
		return "mbid:" + record.RecordingMBID
	}

	return "name:" + strings.ToLower(record.ArtistName) +
		nameSeparator + strings.ToLower(record.TrackName)
}
