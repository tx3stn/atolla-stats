package listens_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/listens/listenstest"
)

const (
	userID  int64 = 1
	tokenID int64 = 2
)

var errStore = errors.New("store failed")

func TestServiceSubmit(t *testing.T) {
	t.Parallel()

	now := time.Now().Unix()
	valid := listens.Listen{
		ListenedAt:     new(int64(1765195200)),
		ArtistName:     "Test Artist",
		TrackName:      "Test Track",
		ReleaseName:    "Test Release",
		AdditionalInfo: map[string]any{"submission_client": "test-client"},
	}
	validRecord := listens.Record{
		ListenedAt:     1765195200,
		ArtistName:     "Test Artist",
		TrackName:      "Test Track",
		ReleaseName:    "Test Release",
		AdditionalInfo: map[string]any{"submission_client": "test-client"},
		DedupeKey:      "name:test artist␟test track",
	}
	playingNow := listens.Listen{ArtistName: "Test Artist", TrackName: "Test Track"}
	withListenedAt := func(listenedAt int64) listens.Listen {
		listen := valid
		listen.ListenedAt = &listenedAt

		return listen
	}
	withRecordListenedAt := func(listenedAt int64) listens.Record {
		record := validRecord
		record.ListenedAt = listenedAt

		return record
	}
	storing := func(records ...listens.Record) func(t *testing.T) *listenstest.MockRepository {
		return func(t *testing.T) *listenstest.MockRepository {
			t.Helper()

			m := listenstest.NewMockRepository(t)
			m.EXPECT().StoreListens(mock.Anything, userID, tokenID, records).Return(nil).Once()

			return m
		}
	}
	notStoring := func(t *testing.T) *listenstest.MockRepository {
		t.Helper()

		return listenstest.NewMockRepository(t)
	}

	testCases := map[string]struct {
		listenType    listens.ListenType
		listens       []listens.Listen
		repo          func(t *testing.T) *listenstest.MockRepository
		expectedError error
	}{
		"StoresListenWhenSingle": {
			listenType: listens.TypeSingle,
			listens:    []listens.Listen{valid},
			repo:       storing(validRecord),
		},
		"StoresEveryListenWhenImport": {
			listenType: listens.TypeImport,
			listens:    []listens.Listen{valid, withListenedAt(1765195201)},
			repo:       storing(validRecord, withRecordListenedAt(1765195201)),
		},
		"StoresTrimmedNamesWhenNamesHaveWhitespace": {
			listenType: listens.TypeSingle,
			listens: []listens.Listen{{
				ListenedAt:  new(int64(1765195200)),
				ArtistName:  "  Test Artist ",
				TrackName:   "\tTest Track\n",
				ReleaseName: "   ",
			}},
			repo: storing(listens.Record{
				ListenedAt: 1765195200,
				ArtistName: "Test Artist",
				TrackName:  "Test Track",
				DedupeKey:  "name:test artist␟test track",
			}),
		},
		"StoresListenWhenListenedAtIsMinimum": {
			listenType: listens.TypeSingle,
			listens:    []listens.Listen{withListenedAt(1033430400)},
			repo:       storing(withRecordListenedAt(1033430400)),
		},
		"StoresListenWhenListenedAtUnderAnHourAhead": {
			listenType: listens.TypeSingle,
			listens:    []listens.Listen{withListenedAt(now + 59*60)},
			repo:       storing(withRecordListenedAt(now + 59*60)),
		},
		"SkipsStoreWhenPlayingNow": {
			listenType: listens.TypePlayingNow,
			listens:    []listens.Listen{playingNow},
			repo:       notStoring,
		},
		"ReturnsErrorWhenPayloadEmpty": {
			listenType:    listens.TypeImport,
			listens:       []listens.Listen{},
			repo:          notStoring,
			expectedError: listens.ErrNoListens,
		},
		"ReturnsErrorWhenPayloadOver1000": {
			listenType:    listens.TypeImport,
			listens:       make([]listens.Listen, 1001),
			repo:          notStoring,
			expectedError: listens.ErrTooManyListens,
		},
		"ReturnsErrorWhenListenTypeInvalid": {
			listenType:    "unknown",
			listens:       []listens.Listen{valid},
			repo:          notStoring,
			expectedError: listens.ErrInvalidListenType,
		},
		"ReturnsErrorWhenSingleHasTwoListens": {
			listenType:    listens.TypeSingle,
			listens:       []listens.Listen{valid, valid},
			repo:          notStoring,
			expectedError: listens.ErrMoreThanOneListen,
		},
		"ReturnsErrorWhenPlayingNowHasTwoListens": {
			listenType:    listens.TypePlayingNow,
			listens:       []listens.Listen{playingNow, playingNow},
			repo:          notStoring,
			expectedError: listens.ErrMoreThanOneListen,
		},
		"ReturnsErrorWhenListenedAtMissing": {
			listenType:    listens.TypeSingle,
			listens:       []listens.Listen{playingNow},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrListenedAtMissing},
		},
		"ReturnsErrorWhenPlayingNowHasListenedAt": {
			listenType:    listens.TypePlayingNow,
			listens:       []listens.Listen{valid},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrListenedAtNotAllowed},
		},
		"ReturnsErrorWhenListenedAtAnHourAhead": {
			listenType:    listens.TypeSingle,
			listens:       []listens.Listen{withListenedAt(now + 2*60*60)},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrListenedAtTooHigh},
		},
		"ReturnsErrorWhenListenedAtBeforeMinimum": {
			listenType:    listens.TypeSingle,
			listens:       []listens.Listen{withListenedAt(1033430399)},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrListenedAtTooLow},
		},
		"ReturnsErrorWhenTrackNameEmpty": {
			listenType: listens.TypeSingle,
			listens: []listens.Listen{{
				ListenedAt: new(int64(1765195200)),
				ArtistName: "Test Artist",
				TrackName:  " ",
			}},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrTrackNameEmpty},
		},
		"ReturnsErrorWhenArtistNameEmpty": {
			listenType: listens.TypeSingle,
			listens: []listens.Listen{{
				ListenedAt: new(int64(1765195200)),
				TrackName:  "Test Track",
			}},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 0, Err: listens.ErrArtistNameEmpty},
		},
		"ReturnsFirstInvalidListenAndStoresNothingWhenImportHasInvalidListens": {
			listenType: listens.TypeImport,
			listens: []listens.Listen{
				valid,
				withListenedAt(1033430399),
				{ListenedAt: new(int64(1765195200)), ArtistName: "Test Artist"},
			},
			repo:          notStoring,
			expectedError: listens.ListenError{Index: 1, Err: listens.ErrListenedAtTooLow},
		},
		"ReturnsErrorWhenRepositoryFails": {
			listenType: listens.TypeSingle,
			listens:    []listens.Listen{valid},
			repo: func(t *testing.T) *listenstest.MockRepository {
				t.Helper()

				m := listenstest.NewMockRepository(t)
				m.EXPECT().
					StoreListens(mock.Anything, userID, tokenID, []listens.Record{validRecord}).
					Return(errStore).
					Once()

				return m
			},
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := listens.NewService(tc.repo(t)).
				Submit(t.Context(), userID, tokenID, tc.listenType, tc.listens)
			require.ErrorIs(t, err, tc.expectedError)
		})
	}
}
