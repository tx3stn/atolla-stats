package stats_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/stats/statstest"
)

const userID int64 = 1

var errStore = errors.New("store failed")

//nolint:dupl // listing takes its own query and returns its own type
func TestServiceTopTracks(t *testing.T) {
	t.Parallel()

	valid := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenCount,
	}
	with := func(change func(query *stats.Query)) stats.Query {
		query := valid
		change(&query)

		return query
	}
	tracks := []stats.Track{{
		MediaServerID: "test-server",
		TrackID:       "test-track",
		TrackName:     "Test Track",
		ArtistName:    "Test Artist",
		ListenCount:   2,
		ListenedMs:    400000,
	}}
	ranking := func(
		query stats.Query,
		result []stats.Track,
		err error,
	) func(t *testing.T) *statstest.MockRepository {
		return func(t *testing.T) *statstest.MockRepository {
			t.Helper()

			m := statstest.NewMockRepository(t)
			m.EXPECT().TopTracks(mock.Anything, userID, query).Return(result, err).Once()

			return m
		}
	}
	notRanking := func(t *testing.T) *statstest.MockRepository {
		t.Helper()

		return statstest.NewMockRepository(t)
	}

	testCases := map[string]struct {
		query         stats.Query
		repo          func(t *testing.T) *statstest.MockRepository
		expected      []stats.Track
		expectedError error
	}{
		"ReturnsTracksWhenOrderedByListenCount": {
			query:    valid,
			repo:     ranking(valid, tracks, nil),
			expected: tracks,
		},
		"ReturnsTracksWhenOrderedByListenedMs": {
			query: with(func(query *stats.Query) { query.OrderBy = stats.OrderByListenedMs }),
			repo: ranking(
				with(func(query *stats.Query) { query.OrderBy = stats.OrderByListenedMs }),
				tracks,
				nil,
			),
			expected: tracks,
		},
		"ReturnsTracksWhenLimitIsOne": {
			query: with(func(query *stats.Query) { query.Limit = 1 }),
			repo: ranking(
				with(func(query *stats.Query) { query.Limit = 1 }),
				tracks,
				nil,
			),
			expected: tracks,
		},
		"ReturnsTracksWhenLimitIsOneHundred": {
			query: with(func(query *stats.Query) { query.Limit = 100 }),
			repo: ranking(
				with(func(query *stats.Query) { query.Limit = 100 }),
				tracks,
				nil,
			),
			expected: tracks,
		},
		"ReturnsInvalidRangeWhenFromEqualsTo": {
			query:         with(func(query *stats.Query) { query.To = query.From }),
			repo:          notRanking,
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsInvalidRangeWhenFromAfterTo": {
			query: with(func(query *stats.Query) {
				query.From, query.To = query.To, query.From
			}),
			repo:          notRanking,
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsInvalidLimitWhenLimitZero": {
			query:         with(func(query *stats.Query) { query.Limit = 0 }),
			repo:          notRanking,
			expectedError: stats.ErrInvalidLimit,
		},
		"ReturnsInvalidLimitWhenLimitOverOneHundred": {
			query:         with(func(query *stats.Query) { query.Limit = 101 }),
			repo:          notRanking,
			expectedError: stats.ErrInvalidLimit,
		},
		"ReturnsInvalidOrderByWhenOrderByUnknown": {
			query:         with(func(query *stats.Query) { query.OrderBy = "plays" }),
			repo:          notRanking,
			expectedError: stats.ErrInvalidOrderBy,
		},
		"ReturnsErrorWhenRepositoryFails": {
			query:         valid,
			repo:          ranking(valid, nil, errStore),
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := stats.NewService(tc.repo(t)).TopTracks(t.Context(), userID, tc.query)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

// TestServiceTopAlbums checks TopAlbums validates its query. TestServiceTopTracks covers each
// rule, because both use the same checks.
func TestServiceTopAlbums(t *testing.T) {
	t.Parallel()

	valid := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenCount,
	}
	albums := []stats.Album{{
		MediaServerID: "test-server",
		AlbumID:       "test-album",
		AlbumName:     new("Test Album"),
		ListenCount:   3,
		ListenedMs:    600000,
	}}
	ranking := func(
		result []stats.Album,
		err error,
	) func(t *testing.T) *statstest.MockRepository {
		return func(t *testing.T) *statstest.MockRepository {
			t.Helper()

			m := statstest.NewMockRepository(t)
			m.EXPECT().TopAlbums(mock.Anything, userID, valid).Return(result, err).Once()

			return m
		}
	}

	testCases := map[string]struct {
		query         stats.Query
		repo          func(t *testing.T) *statstest.MockRepository
		expected      []stats.Album
		expectedError error
	}{
		"ReturnsAlbumsWhenQueryValid": {
			query:    valid,
			repo:     ranking(albums, nil),
			expected: albums,
		},
		"ReturnsInvalidRangeWhenFromEqualsTo": {
			query: stats.Query{
				From:    valid.From,
				To:      valid.From,
				Limit:   10,
				OrderBy: stats.OrderByListenCount,
			},
			repo: func(t *testing.T) *statstest.MockRepository {
				t.Helper()

				return statstest.NewMockRepository(t)
			},
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsErrorWhenRepositoryFails": {
			query:         valid,
			repo:          ranking(nil, errStore),
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := stats.NewService(tc.repo(t)).TopAlbums(t.Context(), userID, tc.query)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

// TestServiceTopArtists checks TopArtists validates its query. TestServiceTopTracks covers
// each rule, because both use the same checks.
//
//nolint:dupl // each ranking returns its own type
func TestServiceTopArtists(t *testing.T) {
	t.Parallel()

	valid := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenCount,
	}
	artists := []stats.Artist{{
		MediaServerID: "test-server",
		ArtistID:      "test-artist",
		ListenCount:   5,
		ListenedMs:    1000000,
	}}
	ranking := func(
		result []stats.Artist,
		err error,
	) func(t *testing.T) *statstest.MockRepository {
		return func(t *testing.T) *statstest.MockRepository {
			t.Helper()

			m := statstest.NewMockRepository(t)
			m.EXPECT().TopArtists(mock.Anything, userID, valid).Return(result, err).Once()

			return m
		}
	}

	testCases := map[string]struct {
		query         stats.Query
		repo          func(t *testing.T) *statstest.MockRepository
		expected      []stats.Artist
		expectedError error
	}{
		"ReturnsArtistsWhenQueryValid": {
			query:    valid,
			repo:     ranking(artists, nil),
			expected: artists,
		},
		"ReturnsInvalidRangeWhenFromEqualsTo": {
			query: stats.Query{
				From:    valid.From,
				To:      valid.From,
				Limit:   10,
				OrderBy: stats.OrderByListenCount,
			},
			repo: func(t *testing.T) *statstest.MockRepository {
				t.Helper()

				return statstest.NewMockRepository(t)
			},
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsErrorWhenRepositoryFails": {
			query:         valid,
			repo:          ranking(nil, errStore),
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := stats.NewService(tc.repo(t)).TopArtists(t.Context(), userID, tc.query)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

// TestServiceTopPlaylists checks TopPlaylists validates its query. TestServiceTopTracks covers
// each rule, because both use the same checks.
//
//nolint:dupl // each ranking returns its own type
func TestServiceTopPlaylists(t *testing.T) {
	t.Parallel()

	valid := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenedMs,
	}
	playlists := []stats.Playlist{{
		MediaServerID: "test-server",
		PlaylistID:    "test-playlist",
		ListenCount:   8,
		ListenedMs:    1600000,
	}}
	ranking := func(
		result []stats.Playlist,
		err error,
	) func(t *testing.T) *statstest.MockRepository {
		return func(t *testing.T) *statstest.MockRepository {
			t.Helper()

			m := statstest.NewMockRepository(t)
			m.EXPECT().TopPlaylists(mock.Anything, userID, valid).Return(result, err).Once()

			return m
		}
	}

	testCases := map[string]struct {
		query         stats.Query
		repo          func(t *testing.T) *statstest.MockRepository
		expected      []stats.Playlist
		expectedError error
	}{
		"ReturnsPlaylistsWhenQueryValid": {
			query:    valid,
			repo:     ranking(playlists, nil),
			expected: playlists,
		},
		"ReturnsInvalidLimitWhenLimitOverOneHundred": {
			query: stats.Query{
				From:    valid.From,
				To:      valid.To,
				Limit:   101,
				OrderBy: stats.OrderByListenedMs,
			},
			repo: func(t *testing.T) *statstest.MockRepository {
				t.Helper()

				return statstest.NewMockRepository(t)
			},
			expectedError: stats.ErrInvalidLimit,
		},
		"ReturnsErrorWhenRepositoryFails": {
			query:         valid,
			repo:          ranking(nil, errStore),
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := stats.NewService(tc.repo(t)).
				TopPlaylists(t.Context(), userID, tc.query)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

//nolint:dupl // listing takes its own query and returns its own type
func TestServiceListens(t *testing.T) {
	t.Parallel()

	valid := stats.ListensQuery{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.ListenOrderNewest,
	}
	with := func(change func(query *stats.ListensQuery)) stats.ListensQuery {
		query := valid
		change(&query)

		return query
	}
	listens := []stats.Listen{{
		ListenedAt:    time.Date(2025, 11, 2, 12, 0, 0, 0, time.UTC),
		MediaServerID: "test-server",
		TrackID:       "test-track",
		TrackName:     "Test Track",
		ArtistName:    "Test Artist",
		ArtistIDs:     []string{"test-artist"},
	}}
	listing := func(
		query stats.ListensQuery,
		result []stats.Listen,
		err error,
	) func(t *testing.T) *statstest.MockRepository {
		return func(t *testing.T) *statstest.MockRepository {
			t.Helper()

			m := statstest.NewMockRepository(t)
			m.EXPECT().Listens(mock.Anything, userID, query).Return(result, err).Once()

			return m
		}
	}
	notListing := func(t *testing.T) *statstest.MockRepository {
		t.Helper()

		return statstest.NewMockRepository(t)
	}

	testCases := map[string]struct {
		query         stats.ListensQuery
		repo          func(t *testing.T) *statstest.MockRepository
		expected      []stats.Listen
		expectedError error
	}{
		"ReturnsListensWhenNewestFirst": {
			query:    valid,
			repo:     listing(valid, listens, nil),
			expected: listens,
		},
		"ReturnsListensWhenOldestFirst": {
			query: with(
				func(query *stats.ListensQuery) { query.OrderBy = stats.ListenOrderOldest },
			),
			repo: listing(
				with(func(query *stats.ListensQuery) { query.OrderBy = stats.ListenOrderOldest }),
				listens,
				nil,
			),
			expected: listens,
		},
		"ReturnsListensWhenLimitIsOne": {
			query: with(func(query *stats.ListensQuery) { query.Limit = 1 }),
			repo: listing(
				with(func(query *stats.ListensQuery) { query.Limit = 1 }),
				listens,
				nil,
			),
			expected: listens,
		},
		"ReturnsListensWhenLimitIsOneHundred": {
			query: with(func(query *stats.ListensQuery) { query.Limit = 100 }),
			repo: listing(
				with(func(query *stats.ListensQuery) { query.Limit = 100 }),
				listens,
				nil,
			),
			expected: listens,
		},
		"ReturnsInvalidRangeWhenFromEqualsTo": {
			query:         with(func(query *stats.ListensQuery) { query.To = query.From }),
			repo:          notListing,
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsInvalidRangeWhenFromAfterTo": {
			query: with(func(query *stats.ListensQuery) {
				query.From, query.To = query.To, query.From
			}),
			repo:          notListing,
			expectedError: stats.ErrInvalidRange,
		},
		"ReturnsInvalidLimitWhenLimitZero": {
			query:         with(func(query *stats.ListensQuery) { query.Limit = 0 }),
			repo:          notListing,
			expectedError: stats.ErrInvalidLimit,
		},
		"ReturnsInvalidLimitWhenLimitOverOneHundred": {
			query:         with(func(query *stats.ListensQuery) { query.Limit = 101 }),
			repo:          notListing,
			expectedError: stats.ErrInvalidLimit,
		},
		"ReturnsInvalidOrderByWhenOrderByUnknown": {
			query:         with(func(query *stats.ListensQuery) { query.OrderBy = "listenCount" }),
			repo:          notListing,
			expectedError: stats.ErrInvalidOrderBy,
		},
		"ReturnsErrorWhenRepositoryFails": {
			query:         valid,
			repo:          listing(valid, nil, errStore),
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := stats.NewService(tc.repo(t)).Listens(t.Context(), userID, tc.query)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
