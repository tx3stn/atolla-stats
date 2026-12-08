// Package listens validates and stores listens submitted in ListenBrainz's format.
package listens

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ListenType is the kind of batch, as ListenBrainz defines it.
type ListenType string

// The listen types ListenBrainz accepts.
const (
	TypeSingle     ListenType = "single"
	TypePlayingNow ListenType = "playing_now"
	TypeImport     ListenType = "import"
)

const (
	maxListensPerRequest = 1000
	// minListenedAt is 2002-10-01 00:00:00 UTC, ListenBrainz's LISTEN_MINIMUM_TS.
	minListenedAt = 1033430400
	// maxListenedAtSkew is ListenBrainz's API_LISTENED_AT_ALLOWED_SKEW, in seconds.
	maxListenedAtSkew = 60 * 60
	// nameSeparator is U+241F SYMBOL FOR UNIT SEPARATOR. It keeps "a b" + "c" apart from
	// "a" + "b c" in a dedupe key.
	nameSeparator = "␟"
)

// Listen is a submitted listen.
type Listen struct {
	ListenedAt     *int64
	ArtistName     string
	TrackName      string
	ReleaseName    string
	AdditionalInfo map[string]any
}

// Record is a validated listen, ready to store.
type Record struct {
	ListenedAt     int64
	ArtistName     string
	TrackName      string
	ReleaseName    string
	AdditionalInfo map[string]any
	DedupeKey      string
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

func validate(listen Listen, listenType ListenType, now int64) (Record, error) {
	if err := validateListenedAt(listen.ListenedAt, listenType, now); err != nil {
		return Record{}, err
	}

	record := Record{
		ArtistName:     strings.TrimSpace(listen.ArtistName),
		TrackName:      strings.TrimSpace(listen.TrackName),
		ReleaseName:    strings.TrimSpace(listen.ReleaseName),
		AdditionalInfo: listen.AdditionalInfo,
	}

	if listen.ListenedAt != nil {
		record.ListenedAt = *listen.ListenedAt
	}

	switch {
	case record.TrackName == "":
		return Record{}, ErrTrackNameEmpty
	case record.ArtistName == "":
		return Record{}, ErrArtistNameEmpty
	}

	record.DedupeKey = "name:" + strings.ToLower(record.ArtistName) +
		nameSeparator + strings.ToLower(record.TrackName)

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
