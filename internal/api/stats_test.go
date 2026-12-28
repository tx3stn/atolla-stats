package api_test

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

var errRank = errors.New("rank failed")

//nolint:maintidx
func TestGetStatsTracks(t *testing.T) {
	t.Parallel()

	const validPath = "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
		"&limit=10&orderBy=listenCount"

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validQuery := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenCount,
	}

	verifying := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	// verifyingWithoutTouch is for parameter errors, which are answered before the
	// middleware that records the token's use.
	verifyingWithoutTouch := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			return m
		}
	}
	ranking := func(
		query stats.Query,
		result []stats.Track,
		err error,
	) func(t *testing.T) *apitest.MockStatsReader {
		return func(t *testing.T) *apitest.MockStatsReader {
			t.Helper()

			m := apitest.NewMockStatsReader(t)
			m.EXPECT().TopTracks(mock.Anything, int64(1), query).Return(result, err).Once()

			return m
		}
	}
	notRanking := func(t *testing.T) *apitest.MockStatsReader {
		t.Helper()

		return apitest.NewMockStatsReader(t)
	}

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		reader              func(t *testing.T) *apitest.MockStatsReader
		path                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsTracks": {
			verifier: verifying(verified, nil),
			reader: ranking(validQuery, []stats.Track{
				{
					MediaServerID: "test-server",
					TrackID:       "track-a",
					TrackName:     "Test Track",
					ArtistName:    "Test Artist",
					AlbumName:     new("Test Album"),
					ListenCount:   2,
					ListenedMs:    400000,
				},
				{
					MediaServerID: "test-server",
					TrackID:       "track-b",
					TrackName:     "Other Track",
					ArtistName:    "Other Artist",
					ListenCount:   1,
					ListenedMs:    300000,
				},
			}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"tracks": [
					{
						"mediaServerId": "test-server",
						"trackId": "track-a",
						"trackName": "Test Track",
						"artistName": "Test Artist",
						"albumName": "Test Album",
						"listenCount": 2,
						"listenedMs": 400000
					},
					{
						"mediaServerId": "test-server",
						"trackId": "track-b",
						"trackName": "Other Track",
						"artistName": "Other Artist",
						"albumName": null,
						"listenCount": 1,
						"listenedMs": 300000
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoTracks": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, []stats.Track{}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"tracks":[]}`,
		},
		"ReturnsInvalidRangeWhenRangeInvalid": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.From,
				Limit:   10,
				OrderBy: stats.OrderByListenCount,
			}, nil, stats.ErrInvalidRange),
			path: "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-11-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_range","status":400,"title":"invalid range"}`,
		},
		"ReturnsInvalidLimitWhenLimitInvalid": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.To,
				Limit:   101,
				OrderBy: stats.OrderByListenCount,
			}, nil, stats.ErrInvalidLimit),
			path: "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
				"&limit=101&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_limit","status":400,"title":"invalid limit"}`,
		},
		"ReturnsInvalidOrderByWhenOrderByUnknown": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.To,
				Limit:   10,
				OrderBy: "plays",
			}, nil, stats.ErrInvalidOrderBy),
			path: "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
				"&limit=10&orderBy=plays",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInternalWhenRankingFails": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, nil, errRank),
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenMissing": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrMissingToken),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenTokenUnknown": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrUnknownToken),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:            verifying(tokens.Verified{}, errVerify),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidRangeWhenFromMalformed": {
			verifier: verifyingWithoutTouch(verified, nil),
			reader:   notRanking,
			path: "/stats/tracks?from=last-month&to=2025-12-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_range","status":400,"title":"invalid range"}`,
		},
		"ReturnsInvalidRangeWhenToMissing": {
			verifier:            verifyingWithoutTouch(verified, nil),
			reader:              notRanking,
			path:                "/stats/tracks?from=2025-11-01T00:00:00Z&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_range","status":400,"title":"invalid range"}`,
		},
		"ReturnsInvalidLimitWhenLimitNotInteger": {
			verifier: verifyingWithoutTouch(verified, nil),
			reader:   notRanking,
			path: "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
				"&limit=ten&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_limit","status":400,"title":"invalid limit"}`,
		},
		"ReturnsInvalidOrderByWhenOrderByMissing": {
			verifier:            verifyingWithoutTouch(verified, nil),
			reader:              notRanking,
			path:                "/stats/tracks?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z&limit=10",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInvalidTokenWhenFromMalformedAndTokenUnknown": {
			verifier: verifyingWithoutTouch(tokens.Verified{}, tokens.ErrUnknownToken),
			reader:   notRanking,
			path: "/stats/tracks?from=last-month&to=2025-12-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenFromMalformedAndVerifyFails": {
			verifier: verifyingWithoutTouch(tokens.Verified{}, errVerify),
			reader:   notRanking,
			path: "/stats/tracks?from=last-month&to=2025-12-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Token test-token")

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				tc.reader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

// TestGetStatsAlbums checks the albums route's own responses. TestGetStatsTracks covers each
// parameter error, because every stats route shares that handling.
func TestGetStatsAlbums(t *testing.T) {
	t.Parallel()

	const validPath = "/stats/albums?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
		"&limit=10&orderBy=listenedMs"

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validQuery := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   10,
		OrderBy: stats.OrderByListenedMs,
	}

	verifying := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	ranking := func(
		query stats.Query,
		result []stats.Album,
		err error,
	) func(t *testing.T) *apitest.MockStatsReader {
		return func(t *testing.T) *apitest.MockStatsReader {
			t.Helper()

			m := apitest.NewMockStatsReader(t)
			m.EXPECT().TopAlbums(mock.Anything, int64(1), query).Return(result, err).Once()

			return m
		}
	}
	notRanking := func(t *testing.T) *apitest.MockStatsReader {
		t.Helper()

		return apitest.NewMockStatsReader(t)
	}

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		reader              func(t *testing.T) *apitest.MockStatsReader
		path                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsAlbums": {
			verifier: verifying(verified, nil),
			reader: ranking(validQuery, []stats.Album{
				{
					MediaServerID: "test-server",
					AlbumID:       "album-a",
					ListenCount:   1,
					ListenedMs:    500000,
				},
				{
					MediaServerID: "test-server",
					AlbumID:       "album-b",
					AlbumName:     new("Test Album"),
					ListenCount:   3,
					ListenedMs:    450000,
				},
			}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"albums": [
					{
						"mediaServerId": "test-server",
						"albumId": "album-a",
						"albumName": null,
						"listenCount": 1,
						"listenedMs": 500000
					},
					{
						"mediaServerId": "test-server",
						"albumId": "album-b",
						"albumName": "Test Album",
						"listenCount": 3,
						"listenedMs": 450000
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoAlbums": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, []stats.Album{}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"albums":[]}`,
		},
		"ReturnsInvalidRangeWhenRangeInvalid": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.From,
				Limit:   10,
				OrderBy: stats.OrderByListenedMs,
			}, nil, stats.ErrInvalidRange),
			path: "/stats/albums?from=2025-11-01T00:00:00Z&to=2025-11-01T00:00:00Z" +
				"&limit=10&orderBy=listenedMs",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_range","status":400,"title":"invalid range"}`,
		},
		"ReturnsInvalidLimitWhenLimitNotInteger": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().Verify(mock.Anything, "test-token").Return(verified, nil).Once()

				return m
			},
			reader: notRanking,
			path: "/stats/albums?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
				"&limit=ten&orderBy=listenedMs",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_limit","status":400,"title":"invalid limit"}`,
		},
		"ReturnsInternalWhenRankingFails": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, nil, errRank),
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenUnknown": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrUnknownToken),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:            verifying(tokens.Verified{}, errVerify),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Token test-token")

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				tc.reader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

// TestGetStatsArtists checks the artists route's own responses. TestGetStatsTracks covers
// each parameter error, because every stats route shares that handling.
func TestGetStatsArtists(t *testing.T) {
	t.Parallel()

	const validPath = "/stats/artists?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
		"&limit=5&orderBy=listenCount"

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validQuery := stats.Query{
		From:    time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		Limit:   5,
		OrderBy: stats.OrderByListenCount,
	}

	verifying := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	ranking := func(
		query stats.Query,
		result []stats.Artist,
		err error,
	) func(t *testing.T) *apitest.MockStatsReader {
		return func(t *testing.T) *apitest.MockStatsReader {
			t.Helper()

			m := apitest.NewMockStatsReader(t)
			m.EXPECT().TopArtists(mock.Anything, int64(1), query).Return(result, err).Once()

			return m
		}
	}
	notRanking := func(t *testing.T) *apitest.MockStatsReader {
		t.Helper()

		return apitest.NewMockStatsReader(t)
	}

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		reader              func(t *testing.T) *apitest.MockStatsReader
		path                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsArtists": {
			verifier: verifying(verified, nil),
			reader: ranking(validQuery, []stats.Artist{
				{
					MediaServerID: "test-server",
					ArtistID:      "artist-a",
					ListenCount:   3,
					ListenedMs:    450000,
				},
				{
					MediaServerID: "test-server",
					ArtistID:      "artist-b",
					ListenCount:   2,
					ListenedMs:    550000,
				},
			}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"artists": [
					{
						"mediaServerId": "test-server",
						"artistId": "artist-a",
						"listenCount": 3,
						"listenedMs": 450000
					},
					{
						"mediaServerId": "test-server",
						"artistId": "artist-b",
						"listenCount": 2,
						"listenedMs": 550000
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoArtists": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, []stats.Artist{}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"artists":[]}`,
		},
		"ReturnsInvalidOrderByWhenOrderByUnknown": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.To,
				Limit:   5,
				OrderBy: "plays",
			}, nil, stats.ErrInvalidOrderBy),
			path: "/stats/artists?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z" +
				"&limit=5&orderBy=plays",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInvalidRangeWhenToMissing": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().Verify(mock.Anything, "test-token").Return(verified, nil).Once()

				return m
			},
			reader:              notRanking,
			path:                "/stats/artists?from=2025-11-01T00:00:00Z&limit=5&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_range","status":400,"title":"invalid range"}`,
		},
		"ReturnsInternalWhenRankingFails": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, nil, errRank),
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenMissing": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrMissingToken),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:            verifying(tokens.Verified{}, errVerify),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Token test-token")

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				tc.reader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

// TestGetStatsPlaylists checks the playlists route's own responses. TestGetStatsTracks covers
// each parameter error, because every stats route shares that handling.
func TestGetStatsPlaylists(t *testing.T) {
	t.Parallel()

	const validPath = "/stats/playlists?from=2025-01-01T00:00:00Z&to=2026-01-01T00:00:00Z" +
		"&limit=3&orderBy=listenedMs"

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validQuery := stats.Query{
		From:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Limit:   3,
		OrderBy: stats.OrderByListenedMs,
	}

	verifying := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	ranking := func(
		query stats.Query,
		result []stats.Playlist,
		err error,
	) func(t *testing.T) *apitest.MockStatsReader {
		return func(t *testing.T) *apitest.MockStatsReader {
			t.Helper()

			m := apitest.NewMockStatsReader(t)
			m.EXPECT().TopPlaylists(mock.Anything, int64(1), query).Return(result, err).Once()

			return m
		}
	}
	notRanking := func(t *testing.T) *apitest.MockStatsReader {
		t.Helper()

		return apitest.NewMockStatsReader(t)
	}

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		reader              func(t *testing.T) *apitest.MockStatsReader
		path                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsPlaylists": {
			verifier: verifying(verified, nil),
			reader: ranking(validQuery, []stats.Playlist{
				{
					MediaServerID: "test-server",
					PlaylistID:    "playlist-a",
					ListenCount:   40,
					ListenedMs:    9600000,
				},
				{
					MediaServerID: "test-server",
					PlaylistID:    "playlist-b",
					ListenCount:   52,
					ListenedMs:    8840000,
				},
			}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"playlists": [
					{
						"mediaServerId": "test-server",
						"playlistId": "playlist-a",
						"listenCount": 40,
						"listenedMs": 9600000
					},
					{
						"mediaServerId": "test-server",
						"playlistId": "playlist-b",
						"listenCount": 52,
						"listenedMs": 8840000
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoPlaylists": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, []stats.Playlist{}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"playlists":[]}`,
		},
		"ReturnsInvalidLimitWhenLimitInvalid": {
			verifier: verifying(verified, nil),
			reader: ranking(stats.Query{
				From:    validQuery.From,
				To:      validQuery.To,
				Limit:   0,
				OrderBy: stats.OrderByListenedMs,
			}, nil, stats.ErrInvalidLimit),
			path: "/stats/playlists?from=2025-01-01T00:00:00Z&to=2026-01-01T00:00:00Z" +
				"&limit=0&orderBy=listenedMs",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_limit","status":400,"title":"invalid limit"}`,
		},
		"ReturnsInvalidOrderByWhenOrderByMissing": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().Verify(mock.Anything, "test-token").Return(verified, nil).Once()

				return m
			},
			reader:              notRanking,
			path:                "/stats/playlists?from=2025-01-01T00:00:00Z&to=2026-01-01T00:00:00Z&limit=3",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInternalWhenRankingFails": {
			verifier:            verifying(verified, nil),
			reader:              ranking(validQuery, nil, errRank),
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenUnknown": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrUnknownToken),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:            verifying(tokens.Verified{}, errVerify),
			reader:              notRanking,
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Token test-token")

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				tc.reader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

// TestGetStatsListens checks the listens route's own responses. TestGetStatsTracks covers
// each parameter error, because every stats route shares that handling.
func TestGetStatsListens(t *testing.T) {
	t.Parallel()

	const validPath = "/stats/listens?from=1970-01-01T00:00:00Z&to=2026-01-01T00:00:00Z" +
		"&limit=1&orderBy=oldest"

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validQuery := stats.ListensQuery{
		From:    time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
		To:      time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Limit:   1,
		OrderBy: stats.ListenOrderOldest,
	}

	verifying := func(
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, "test-token").Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	listing := func(
		query stats.ListensQuery,
		result []stats.Listen,
		err error,
	) func(t *testing.T) *apitest.MockStatsReader {
		return func(t *testing.T) *apitest.MockStatsReader {
			t.Helper()

			m := apitest.NewMockStatsReader(t)
			m.EXPECT().Listens(mock.Anything, int64(1), query).Return(result, err).Once()

			return m
		}
	}
	notListing := func(t *testing.T) *apitest.MockStatsReader {
		t.Helper()

		return apitest.NewMockStatsReader(t)
	}

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		reader              func(t *testing.T) *apitest.MockStatsReader
		path                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsListens": {
			verifier: verifying(verified, nil),
			reader: listing(validQuery, []stats.Listen{
				{
					ListenedAt:    time.Date(2025, 11, 2, 12, 0, 0, 0, time.UTC),
					MediaServerID: "test-server",
					TrackID:       "track-a",
					TrackName:     "Test Track",
					ArtistName:    "Test Artist",
					ArtistIDs:     []string{"artist-a", "artist-b"},
					AlbumID:       new("album-a"),
					AlbumName:     new("Test Album"),
					PlaylistID:    new("playlist-a"),
					ListenedMs:    new(int64(215000)),
				},
				{
					ListenedAt:    time.Date(2025, 11, 2, 12, 5, 0, 0, time.UTC),
					MediaServerID: "test-server",
					TrackID:       "track-b",
					TrackName:     "Other Track",
					ArtistName:    "Other Artist",
					ArtistIDs:     []string{},
				},
			}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"listens": [
					{
						"listenedAt": "2025-11-02T12:00:00Z",
						"mediaServerId": "test-server",
						"trackId": "track-a",
						"trackName": "Test Track",
						"artistName": "Test Artist",
						"artistIds": ["artist-a", "artist-b"],
						"albumId": "album-a",
						"albumName": "Test Album",
						"playlistId": "playlist-a",
						"listenedMs": 215000
					},
					{
						"listenedAt": "2025-11-02T12:05:00Z",
						"mediaServerId": "test-server",
						"trackId": "track-b",
						"trackName": "Other Track",
						"artistName": "Other Artist",
						"artistIds": [],
						"albumId": null,
						"albumName": null,
						"playlistId": null,
						"listenedMs": null
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoListens": {
			verifier:            verifying(verified, nil),
			reader:              listing(validQuery, []stats.Listen{}, nil),
			path:                validPath,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"listens":[]}`,
		},
		"ReturnsInvalidOrderByWhenOrderByUnknown": {
			verifier: verifying(verified, nil),
			reader: listing(stats.ListensQuery{
				From:    validQuery.From,
				To:      validQuery.To,
				Limit:   1,
				OrderBy: "listenCount",
			}, nil, stats.ErrInvalidOrderBy),
			path: "/stats/listens?from=1970-01-01T00:00:00Z&to=2026-01-01T00:00:00Z" +
				"&limit=1&orderBy=listenCount",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInvalidOrderByWhenOrderByMissing": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().Verify(mock.Anything, "test-token").Return(verified, nil).Once()

				return m
			},
			reader:              notListing,
			path:                "/stats/listens?from=1970-01-01T00:00:00Z&to=2026-01-01T00:00:00Z&limit=1",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody: `{"code":"invalid_order_by","status":400,` +
				`"title":"invalid order by"}`,
		},
		"ReturnsInternalWhenListingFails": {
			verifier:            verifying(verified, nil),
			reader:              listing(validQuery, nil, errList),
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenUnknown": {
			verifier:            verifying(tokens.Verified{}, tokens.ErrUnknownToken),
			reader:              notListing,
			path:                validPath,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:            verifying(tokens.Verified{}, errVerify),
			reader:              notListing,
			path:                validPath,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Token test-token")

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				tc.reader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}
