package listens_test

import (
	"errors"
	"strings"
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
	// bodySize is a body size well inside the 10240 bytes allowed per listen.
	bodySize int64 = 200
)

var errStore = errors.New("store failed")

func TestServiceSubmit(t *testing.T) {
	t.Parallel()

	now := time.Now().Unix()
	valid := listens.Listen{
		ListenedAt:       new(int64(1765195200)),
		ArtistName:       "Test Artist",
		TrackName:        "Test Track",
		ReleaseName:      "Test Release",
		SubmissionClient: "test-client",
		AdditionalInfo:   []byte(`{"submission_client":"test-client"}`),
	}
	validRecord := listens.Record{
		ListenedAt:       1765195200,
		ArtistName:       "Test Artist",
		TrackName:        "Test Track",
		ReleaseName:      "Test Release",
		SubmissionClient: "test-client",
		AdditionalInfo:   []byte(`{"submission_client":"test-client"}`),
		DedupeKey:        "name:test artist␟test track",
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
		bodySize      int64
		repo          func(t *testing.T) *listenstest.MockRepository
		expectedError error
	}{
		"StoresListensWhenBodyAtLimitForListenCount": {
			listenType: listens.TypeImport,
			listens:    []listens.Listen{valid, withListenedAt(1765195201)},
			bodySize:   2 * 10240,
			repo:       storing(validRecord, withRecordListenedAt(1765195201)),
		},
		"ReturnsErrorWhenBodyOverLimitForListenCount": {
			listenType:    listens.TypeSingle,
			listens:       []listens.Listen{valid},
			bodySize:      10241,
			repo:          notStoring,
			expectedError: listens.ErrListensTooLarge,
		},
		"ReturnsEmptyPayloadErrorBeforeBodySizeError": {
			listenType:    listens.TypeImport,
			listens:       []listens.Listen{},
			bodySize:      10241,
			repo:          notStoring,
			expectedError: listens.ErrNoListens,
		},
		"ReturnsBodySizeErrorBeforeListenTypeError": {
			listenType:    "unknown",
			listens:       []listens.Listen{valid},
			bodySize:      10241,
			repo:          notStoring,
			expectedError: listens.ErrListensTooLarge,
		},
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
				Submit(t.Context(), userID, tokenID, tc.listenType, tc.listens, tc.bodySize)
			require.ErrorIs(t, err, tc.expectedError)
		})
	}
}

const testMBID = "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b"

func baseListen() listens.Listen {
	return listens.Listen{
		ListenedAt: new(int64(1765195200)),
		ArtistName: "Test Artist",
		TrackName:  "Test Track",
	}
}

func baseRecord() listens.Record {
	return listens.Record{
		ListenedAt: 1765195200,
		ArtistName: "Test Artist",
		TrackName:  "Test Track",
		DedupeKey:  "name:test artist␟test track",
	}
}

func TestServiceSubmitRejectsAdditionalInfo(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		modify        func(listen *listens.Listen)
		expectedError listens.Error
	}{
		"ReturnsErrorWhenTagsOver50": {
			modify:        func(listen *listens.Listen) { listen.Tags = make([]string, 51) },
			expectedError: listens.ErrTooManyTags,
		},
		"ReturnsErrorWhenTagOver64Characters": {
			modify: func(listen *listens.Listen) {
				listen.Tags = []string{strings.Repeat("a", 65)}
			},
			expectedError: listens.ErrTagTooLong,
		},
		"ReturnsErrorWhenDurationAndDurationMsSent": {
			modify: func(listen *listens.Listen) {
				listen.Duration = new(int64(215))
				listen.DurationMs = new(int64(215000))
			},
			expectedError: listens.ErrDurationAndDurationMs,
		},
		"ReturnsErrorWhenDurationZero": {
			modify:        func(listen *listens.Listen) { listen.Duration = new(int64(0)) },
			expectedError: listens.ErrDurationInvalid,
		},
		"ReturnsErrorWhenDurationOver24Days": {
			modify:        func(listen *listens.Listen) { listen.Duration = new(int64(2073601)) },
			expectedError: listens.ErrDurationTooLarge,
		},
		"ReturnsErrorWhenDurationMsNegative": {
			modify:        func(listen *listens.Listen) { listen.DurationMs = new(int64(-1)) },
			expectedError: listens.ErrDurationMsInvalid,
		},
		"ReturnsErrorWhenDurationMsOver24Days": {
			modify:        func(listen *listens.Listen) { listen.DurationMs = new(int64(2073600001)) },
			expectedError: listens.ErrDurationMsTooLarge,
		},
		"ReturnsErrorWhenDurationPlayedAndDurationPlayedMsSent": {
			modify: func(listen *listens.Listen) {
				listen.DurationPlayed = new(int64(200))
				listen.DurationPlayedMs = new(int64(200000))
			},
			expectedError: listens.ErrDurationPlayedAndDurationPlayedMs,
		},
		"ReturnsErrorWhenDurationPlayedZero": {
			modify:        func(listen *listens.Listen) { listen.DurationPlayed = new(int64(0)) },
			expectedError: listens.ErrDurationPlayedInvalid,
		},
		"ReturnsErrorWhenDurationPlayedOver24Days": {
			modify:        func(listen *listens.Listen) { listen.DurationPlayed = new(int64(2073601)) },
			expectedError: listens.ErrDurationPlayedTooLarge,
		},
		"ReturnsErrorWhenDurationPlayedMsZero": {
			modify:        func(listen *listens.Listen) { listen.DurationPlayedMs = new(int64(0)) },
			expectedError: listens.ErrDurationPlayedMsInvalid,
		},
		"ReturnsErrorWhenDurationPlayedMsOver24Days": {
			modify: func(listen *listens.Listen) {
				listen.DurationPlayedMs = new(int64(2073600001))
			},
			expectedError: listens.ErrDurationPlayedMsTooLarge,
		},
		"ReturnsErrorWhenReleaseMBIDInvalid": {
			modify:        func(listen *listens.Listen) { listen.ReleaseMBID = "not-a-uuid" },
			expectedError: listens.ErrReleaseMBIDInvalid,
		},
		"ReturnsErrorWhenRecordingMBIDInvalid": {
			modify:        func(listen *listens.Listen) { listen.RecordingMBID = "not-a-uuid" },
			expectedError: listens.ErrRecordingMBIDInvalid,
		},
		"ReturnsErrorWhenReleaseGroupMBIDInvalid": {
			modify:        func(listen *listens.Listen) { listen.ReleaseGroupMBID = "not-a-uuid" },
			expectedError: listens.ErrReleaseGroupMBIDInvalid,
		},
		"ReturnsErrorWhenTrackMBIDInvalid": {
			modify:        func(listen *listens.Listen) { listen.TrackMBID = "not-a-uuid" },
			expectedError: listens.ErrTrackMBIDInvalid,
		},
		"ReturnsErrorWhenArtistMBIDInvalid": {
			modify: func(listen *listens.Listen) {
				listen.ArtistMBIDs = []string{testMBID, "not-a-uuid"}
			},
			expectedError: listens.ErrArtistMBIDsInvalid,
		},
		"ReturnsErrorWhenWorkMBIDInvalid": {
			modify:        func(listen *listens.Listen) { listen.WorkMBIDs = []string{"not-a-uuid"} },
			expectedError: listens.ErrWorkMBIDsInvalid,
		},
		"ReturnsErrorWhenMediaServerUnknown": {
			modify:        func(listen *listens.Listen) { listen.MediaServer = new("plex") },
			expectedError: listens.ErrMediaServerInvalid,
		},
		"ReturnsErrorWhenMediaServerEmpty": {
			modify:        func(listen *listens.Listen) { listen.MediaServer = new("") },
			expectedError: listens.ErrMediaServerInvalid,
		},
		"ReturnsTagErrorBeforeDurationError": {
			modify: func(listen *listens.Listen) {
				listen.Tags = make([]string, 51)
				listen.Duration = new(int64(0))
			},
			expectedError: listens.ErrTooManyTags,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			listen := baseListen()
			tc.modify(&listen)

			err := listens.NewService(listenstest.NewMockRepository(t)).
				Submit(
					t.Context(),
					userID,
					tokenID,
					listens.TypeSingle,
					[]listens.Listen{listen},
					bodySize,
				)
			require.ErrorIs(t, err, listens.ListenError{Index: 0, Err: tc.expectedError})
		})
	}
}

func TestServiceSubmitStoresRecord(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		modify func(listen *listens.Listen)
		expect func(record *listens.Record)
	}{
		"ConvertsSecondsToMilliseconds": {
			modify: func(listen *listens.Listen) {
				listen.Duration = new(int64(215))
				listen.DurationPlayed = new(int64(200))
			},
			expect: func(record *listens.Record) {
				record.DurationMs = 215000
				record.DurationPlayedMs = 200000
			},
		},
		"KeepsMilliseconds": {
			modify: func(listen *listens.Listen) {
				listen.DurationMs = new(int64(215000))
				listen.DurationPlayedMs = new(int64(200000))
			},
			expect: func(record *listens.Record) {
				record.DurationMs = 215000
				record.DurationPlayedMs = 200000
			},
		},
		"DropsEmptyMBIDs": {
			modify: func(listen *listens.Listen) {
				listen.RecordingMBID = ""
				listen.ArtistMBIDs = []string{"", testMBID}
				listen.WorkMBIDs = []string{""}
			},
			expect: func(record *listens.Record) {
				record.Artists = []listens.Artist{
					{Kind: listens.ArtistKindMusicBrainz, ID: testMBID},
				}
			},
		},
		"AcceptsMBIDInEveryUUIDForm": {
			modify: func(listen *listens.Listen) {
				listen.ReleaseMBID = "{" + testMBID + "}"
				listen.RecordingMBID = "urn:uuid:" + testMBID
				listen.ReleaseGroupMBID = strings.ToUpper(strings.ReplaceAll(testMBID, "-", ""))
			},
			expect: func(record *listens.Record) {
				record.ReleaseMBID = "{" + testMBID + "}"
				record.RecordingMBID = "urn:uuid:" + testMBID
				record.ReleaseGroupMBID = strings.ToUpper(strings.ReplaceAll(testMBID, "-", ""))
				record.DedupeKey = "mbid:urn:uuid:" + testMBID
			},
		},
		"AcceptsTagOf64MultibyteCharacters": {
			modify: func(listen *listens.Listen) {
				listen.Tags = []string{strings.Repeat("é", 64)}
			},
			expect: func(record *listens.Record) {
				record.Tags = []string{strings.Repeat("é", 64)}
			},
		},
		"StoresEveryKeyAndUsesMediaServerIDsForDedupeKey": {
			modify: func(listen *listens.Listen) {
				listen.DurationMs = new(int64(215000))
				listen.DurationPlayedMs = new(int64(200000))
				listen.RecordingMBID = testMBID
				listen.ReleaseMBID = testMBID
				listen.ReleaseGroupMBID = testMBID
				listen.TrackMBID = testMBID
				listen.ArtistMBIDs = []string{testMBID}
				listen.WorkMBIDs = []string{testMBID}
				listen.Tags = []string{"rock"}
				listen.SubmissionClient = "atolla"
				listen.SubmissionClientVersion = "1.0.0"
				listen.MediaServer = new("jellyfin")
				listen.MediaServerID = "test-server"
				listen.MediaServerItemID = "test-item"
				listen.MediaServerAlbumID = "test-album"
				listen.MediaServerPlaylistID = "test-playlist"
				listen.MediaServerArtistIDs = []string{"test-artist"}
				listen.MediaServerAlbumArtistIDs = []string{"test-album-artist"}
			},
			expect: func(record *listens.Record) {
				record.DurationMs = 215000
				record.DurationPlayedMs = 200000
				record.RecordingMBID = testMBID
				record.ReleaseMBID = testMBID
				record.ReleaseGroupMBID = testMBID
				record.Tags = []string{"rock"}
				record.SubmissionClient = "atolla"
				record.SubmissionClientVersion = "1.0.0"
				record.MediaServer = "jellyfin"
				record.MediaServerID = "test-server"
				record.MediaServerItemID = "test-item"
				record.MediaServerAlbumID = "test-album"
				record.MediaServerPlaylistID = "test-playlist"
				record.Artists = []listens.Artist{
					{Kind: listens.ArtistKindMediaServer, ID: "test-artist"},
					{Kind: listens.ArtistKindMediaServerAlbum, ID: "test-album-artist"},
					{Kind: listens.ArtistKindMusicBrainz, ID: testMBID},
				}
				record.DedupeKey = "ms:test-server:test-item"
			},
		},
		"UsesRecordingMBIDForDedupeKeyWhenMediaServerItemIDMissing": {
			modify: func(listen *listens.Listen) {
				listen.MediaServerID = "test-server"
				listen.RecordingMBID = testMBID
			},
			expect: func(record *listens.Record) {
				record.MediaServerID = "test-server"
				record.RecordingMBID = testMBID
				record.DedupeKey = "mbid:" + testMBID
			},
		},
		"UsesNamesForDedupeKeyWhenNoIDs": {
			modify: func(_ *listens.Listen) {},
			expect: func(_ *listens.Record) {},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			listen := baseListen()
			tc.modify(&listen)

			expected := baseRecord()
			tc.expect(&expected)

			repo := listenstest.NewMockRepository(t)
			repo.EXPECT().
				StoreListens(mock.Anything, userID, tokenID, []listens.Record{expected}).
				Return(nil).
				Once()

			require.NoError(
				t,
				listens.NewService(repo).
					Submit(
						t.Context(),
						userID,
						tokenID,
						listens.TypeSingle,
						[]listens.Listen{listen},
						bodySize,
					),
			)
		})
	}
}
