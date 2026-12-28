package store_test

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/store"
)

func TestTopTracks(t *testing.T) {
	t.Parallel()

	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	inWindow := from.Unix() + 3600

	listen := func(listenedAt int64, itemID string, playedMs int64) listens.Record {
		return listens.Record{
			ListenedAt:        listenedAt,
			ArtistName:        "Test Artist",
			TrackName:         "Test Track",
			ReleaseName:       "Test Album",
			DurationPlayedMs:  playedMs,
			MediaServer:       "jellyfin",
			MediaServerID:     "test-server",
			MediaServerItemID: itemID,
			DedupeKey:         "ms:test-server:" + itemID,
		}
	}
	track := func(trackID string, listenCount, listenedMs int64) stats.Track {
		return stats.Track{
			MediaServerID: "test-server",
			TrackID:       trackID,
			TrackName:     "Test Track",
			ArtistName:    "Test Artist",
			AlbumName:     new("Test Album"),
			ListenCount:   listenCount,
			ListenedMs:    listenedMs,
		}
	}
	query := func(orderBy stats.OrderBy, limit int64) stats.Query {
		return stats.Query{From: from, To: to, Limit: limit, OrderBy: orderBy}
	}
	// twoShortOneLong has track-a played twice for 100s and track-b once for 300s.
	twoShortOneLong := []listens.Record{
		listen(inWindow, "track-a", 100000),
		listen(inWindow+1, "track-a", 100000),
		listen(inWindow+2, "track-b", 300000),
	}

	testCases := map[string]struct {
		userListens  []listens.Record
		otherListens []listens.Record
		query        stats.Query
		expected     []stats.Track
	}{
		"RanksByListenCount": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 10),
			expected: []stats.Track{
				track("track-a", 2, 200000),
				track("track-b", 1, 300000),
			},
		},
		"RanksByListenedMs": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenedMs, 10),
			expected: []stats.Track{
				track("track-b", 1, 300000),
				track("track-a", 2, 200000),
			},
		},
		"BreaksListenCountTiesOnListenedMsThenTrackID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", 200000),
				listen(inWindow+1, "track-a", 100000),
				listen(inWindow+2, "track-b", 200000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Track{
				track("track-b", 1, 200000),
				track("track-c", 1, 200000),
				track("track-a", 1, 100000),
			},
		},
		"BreaksListenedMsTiesOnListenCountThenTrackID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", 200000),
				listen(inWindow+1, "track-a", 100000),
				listen(inWindow+2, "track-a", 100000),
				listen(inWindow+3, "track-b", 200000),
			},
			query: query(stats.OrderByListenedMs, 10),
			expected: []stats.Track{
				track("track-a", 2, 200000),
				track("track-b", 1, 200000),
				track("track-c", 1, 200000),
			},
		},
		"IncludesFromAndExcludesTo": {
			userListens: []listens.Record{
				listen(from.Unix()-1, "before-from", 100000),
				listen(from.Unix(), "at-from", 100000),
				listen(to.Unix()-1, "before-to", 100000),
				listen(to.Unix(), "at-to", 100000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Track{
				track("at-from", 1, 100000),
				track("before-to", 1, 100000),
			},
		},
		"LeavesOutOtherUsersListens": {
			userListens: []listens.Record{listen(inWindow, "track-a", 100000)},
			otherListens: []listens.Record{
				listen(inWindow, "track-b", 100000),
				listen(inWindow+1, "track-b", 100000),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Track{track("track-a", 1, 100000)},
		},
		"LeavesOutListensWithoutMediaServerIDs": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000),
				{
					ListenedAt: inWindow + 1,
					ArtistName: "Test Artist",
					TrackName:  "Test Track",
					DedupeKey:  "name:test artist␟test track",
				},
				{
					ListenedAt:    inWindow + 2,
					ArtistName:    "Test Artist",
					TrackName:     "Test Track",
					MediaServerID: "test-server",
					DedupeKey:     "name:test artist␟test track",
				},
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Track{track("track-a", 1, 100000)},
		},
		"SeparatesSameTrackIDOnTwoServers": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000),
				func() listens.Record {
					record := listen(inWindow+1, "track-a", 100000)
					record.MediaServerID = "other-server"
					record.DedupeKey = "ms:other-server:track-a"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Track{
				func() stats.Track {
					other := track("track-a", 1, 100000)
					other.MediaServerID = "other-server"

					return other
				}(),
				track("track-a", 1, 100000),
			},
		},
		"ReturnsNamesFromLatestListen": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow+1, "track-a", 100000)
					record.TrackName = "New Track"
					record.ArtistName = "New Artist"
					record.ReleaseName = ""

					return record
				}(),
				func() listens.Record {
					record := listen(inWindow, "track-a", 100000)
					record.TrackName = "Old Track"
					record.ArtistName = "Old Artist"
					record.ReleaseName = "Old Album"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Track{{
				MediaServerID: "test-server",
				TrackID:       "track-a",
				TrackName:     "New Track",
				ArtistName:    "New Artist",
				ListenCount:   2,
				ListenedMs:    200000,
			}},
		},
		"AddsNothingForListenWithoutPlayedTime": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000),
				listen(inWindow+1, "track-a", 0),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Track{track("track-a", 2, 100000)},
		},
		"ReturnsAtMostLimit": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 1),
			expected:    []stats.Track{track("track-a", 2, 200000)},
		},
		"ReturnsEmptyWhenNoListens": {
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Track{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			userID := storeListens(t, s, "test-user", tc.userListens)
			storeListens(t, s, "other-user", tc.otherListens)

			actual, err := s.TopTracks(t.Context(), userID, tc.query)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestTopAlbums(t *testing.T) {
	t.Parallel()

	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	inWindow := from.Unix() + 3600

	listen := func(listenedAt int64, itemID, albumID string, playedMs int64) listens.Record {
		return listens.Record{
			ListenedAt:         listenedAt,
			ArtistName:         "Test Artist",
			TrackName:          "Test Track",
			ReleaseName:        "Test Album",
			DurationPlayedMs:   playedMs,
			MediaServer:        "jellyfin",
			MediaServerID:      "test-server",
			MediaServerItemID:  itemID,
			MediaServerAlbumID: albumID,
			DedupeKey:          "ms:test-server:" + itemID,
		}
	}
	album := func(albumID string, listenCount, listenedMs int64) stats.Album {
		return stats.Album{
			MediaServerID: "test-server",
			AlbumID:       albumID,
			AlbumName:     new("Test Album"),
			ListenCount:   listenCount,
			ListenedMs:    listenedMs,
		}
	}
	query := func(orderBy stats.OrderBy, limit int64) stats.Query {
		return stats.Query{From: from, To: to, Limit: limit, OrderBy: orderBy}
	}
	// twoShortOneLong has album-a played twice for 100s and album-b once for 300s.
	twoShortOneLong := []listens.Record{
		listen(inWindow, "track-a", "album-a", 100000),
		listen(inWindow+1, "track-a", "album-a", 100000),
		listen(inWindow+2, "track-b", "album-b", 300000),
	}

	testCases := map[string]struct {
		userListens  []listens.Record
		otherListens []listens.Record
		query        stats.Query
		expected     []stats.Album
	}{
		"RanksByListenCount": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 10),
			expected: []stats.Album{
				album("album-a", 2, 200000),
				album("album-b", 1, 300000),
			},
		},
		"RanksByListenedMs": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenedMs, 10),
			expected: []stats.Album{
				album("album-b", 1, 300000),
				album("album-a", 2, 200000),
			},
		},
		"CountsEveryTrackOnAlbum": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", "album-a", 100000),
				listen(inWindow+1, "track-b", "album-a", 200000),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Album{album("album-a", 2, 300000)},
		},
		"BreaksListenCountTiesOnListenedMsThenAlbumID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", "album-c", 200000),
				listen(inWindow+1, "track-a", "album-a", 100000),
				listen(inWindow+2, "track-b", "album-b", 200000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Album{
				album("album-b", 1, 200000),
				album("album-c", 1, 200000),
				album("album-a", 1, 100000),
			},
		},
		"BreaksListenedMsTiesOnListenCountThenAlbumID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", "album-c", 200000),
				listen(inWindow+1, "track-a", "album-a", 100000),
				listen(inWindow+2, "track-a", "album-a", 100000),
				listen(inWindow+3, "track-b", "album-b", 200000),
			},
			query: query(stats.OrderByListenedMs, 10),
			expected: []stats.Album{
				album("album-a", 2, 200000),
				album("album-b", 1, 200000),
				album("album-c", 1, 200000),
			},
		},
		"IncludesFromAndExcludesTo": {
			userListens: []listens.Record{
				listen(from.Unix()-1, "track-a", "before-from", 100000),
				listen(from.Unix(), "track-b", "at-from", 100000),
				listen(to.Unix()-1, "track-c", "before-to", 100000),
				listen(to.Unix(), "track-d", "at-to", 100000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Album{
				album("at-from", 1, 100000),
				album("before-to", 1, 100000),
			},
		},
		"LeavesOutOtherUsersListens": {
			userListens: []listens.Record{listen(inWindow, "track-a", "album-a", 100000)},
			otherListens: []listens.Record{
				listen(inWindow, "track-b", "album-b", 100000),
				listen(inWindow+1, "track-b", "album-b", 100000),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Album{album("album-a", 1, 100000)},
		},
		"LeavesOutListensWithoutMediaServerOrAlbumIDs": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", "album-a", 100000),
				listen(inWindow+1, "track-b", "", 100000),
				{
					ListenedAt:         inWindow + 2,
					ArtistName:         "Test Artist",
					TrackName:          "Test Track",
					MediaServerAlbumID: "album-c",
					DedupeKey:          "name:test artist␟test track",
				},
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Album{album("album-a", 1, 100000)},
		},
		"SeparatesSameAlbumIDOnTwoServers": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", "album-a", 100000),
				func() listens.Record {
					record := listen(inWindow+1, "track-a", "album-a", 100000)
					record.MediaServerID = "other-server"
					record.DedupeKey = "ms:other-server:track-a"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Album{
				func() stats.Album {
					other := album("album-a", 1, 100000)
					other.MediaServerID = "other-server"

					return other
				}(),
				album("album-a", 1, 100000),
			},
		},
		"ReturnsNameFromLatestListen": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow+1, "track-a", "album-a", 100000)
					record.ReleaseName = ""

					return record
				}(),
				func() listens.Record {
					record := listen(inWindow, "track-b", "album-a", 100000)
					record.ReleaseName = "Old Album"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Album{{
				MediaServerID: "test-server",
				AlbumID:       "album-a",
				ListenCount:   2,
				ListenedMs:    200000,
			}},
		},
		"ReturnsAtMostLimit": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 1),
			expected:    []stats.Album{album("album-a", 2, 200000)},
		},
		"ReturnsEmptyWhenNoListens": {
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Album{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			userID := storeListens(t, s, "test-user", tc.userListens)
			storeListens(t, s, "other-user", tc.otherListens)

			actual, err := s.TopAlbums(t.Context(), userID, tc.query)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestTopArtists(t *testing.T) {
	t.Parallel()

	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	inWindow := from.Unix() + 3600

	listen := func(
		listenedAt int64,
		itemID string,
		playedMs int64,
		artistIDs ...string,
	) listens.Record {
		record := listens.Record{
			ListenedAt:        listenedAt,
			ArtistName:        "Test Artist",
			TrackName:         "Test Track",
			DurationPlayedMs:  playedMs,
			MediaServer:       "jellyfin",
			MediaServerID:     "test-server",
			MediaServerItemID: itemID,
			DedupeKey:         "ms:test-server:" + itemID,
		}

		for _, artistID := range artistIDs {
			record.Artists = append(record.Artists, listens.Artist{
				Kind: listens.ArtistKindMediaServer,
				ID:   artistID,
			})
		}

		return record
	}
	artist := func(artistID string, listenCount, listenedMs int64) stats.Artist {
		return stats.Artist{
			MediaServerID: "test-server",
			ArtistID:      artistID,
			ListenCount:   listenCount,
			ListenedMs:    listenedMs,
		}
	}
	query := func(orderBy stats.OrderBy, limit int64) stats.Query {
		return stats.Query{From: from, To: to, Limit: limit, OrderBy: orderBy}
	}
	// twoShortOneLong has artist-a played twice for 100s and artist-b once for 300s.
	twoShortOneLong := []listens.Record{
		listen(inWindow, "track-a", 100000, "artist-a"),
		listen(inWindow+1, "track-a", 100000, "artist-a"),
		listen(inWindow+2, "track-b", 300000, "artist-b"),
	}

	testCases := map[string]struct {
		userListens  []listens.Record
		otherListens []listens.Record
		query        stats.Query
		expected     []stats.Artist
	}{
		"RanksByListenCount": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{
				artist("artist-a", 2, 200000),
				artist("artist-b", 1, 300000),
			},
		},
		"RanksByListenedMs": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenedMs, 10),
			expected: []stats.Artist{
				artist("artist-b", 1, 300000),
				artist("artist-a", 2, 200000),
			},
		},
		"CountsListenForEachTrackArtist": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000, "artist-a", "artist-b"),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{
				artist("artist-a", 1, 100000),
				artist("artist-b", 1, 100000),
			},
		},
		"LeavesOutAlbumArtistsAndMusicBrainzArtists": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow, "track-a", 100000, "artist-a")
					record.Artists = append(
						record.Artists,
						listens.Artist{
							Kind: listens.ArtistKindMediaServerAlbum,
							ID:   "album-artist",
						},
						listens.Artist{
							Kind: listens.ArtistKindMusicBrainz,
							ID:   "4d5e6f7a-8b9c-4d0e-1f2a-3b4c5d6e7f8a",
						},
					)

					return record
				}(),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{artist("artist-a", 1, 100000)},
		},
		"BreaksListenCountTiesOnListenedMsThenArtistID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", 200000, "artist-c"),
				listen(inWindow+1, "track-a", 100000, "artist-a"),
				listen(inWindow+2, "track-b", 200000, "artist-b"),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{
				artist("artist-b", 1, 200000),
				artist("artist-c", 1, 200000),
				artist("artist-a", 1, 100000),
			},
		},
		"BreaksListenedMsTiesOnListenCountThenArtistID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", 200000, "artist-c"),
				listen(inWindow+1, "track-a", 100000, "artist-a"),
				listen(inWindow+2, "track-a", 100000, "artist-a"),
				listen(inWindow+3, "track-b", 200000, "artist-b"),
			},
			query: query(stats.OrderByListenedMs, 10),
			expected: []stats.Artist{
				artist("artist-a", 2, 200000),
				artist("artist-b", 1, 200000),
				artist("artist-c", 1, 200000),
			},
		},
		"IncludesFromAndExcludesTo": {
			userListens: []listens.Record{
				listen(from.Unix()-1, "track-a", 100000, "before-from"),
				listen(from.Unix(), "track-b", 100000, "at-from"),
				listen(to.Unix()-1, "track-c", 100000, "before-to"),
				listen(to.Unix(), "track-d", 100000, "at-to"),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{
				artist("at-from", 1, 100000),
				artist("before-to", 1, 100000),
			},
		},
		"LeavesOutOtherUsersListens": {
			userListens: []listens.Record{listen(inWindow, "track-a", 100000, "artist-a")},
			otherListens: []listens.Record{
				listen(inWindow, "track-b", 100000, "artist-b"),
				listen(inWindow+1, "track-b", 100000, "artist-b"),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{artist("artist-a", 1, 100000)},
		},
		"LeavesOutListensWithoutMediaServerID": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000, "artist-a"),
				{
					ListenedAt: inWindow + 1,
					ArtistName: "Test Artist",
					TrackName:  "Test Track",
					Artists: []listens.Artist{
						{Kind: listens.ArtistKindMediaServer, ID: "artist-b"},
					},
					DedupeKey: "name:test artist␟test track",
				},
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{artist("artist-a", 1, 100000)},
		},
		"SeparatesSameArtistIDOnTwoServers": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", 100000, "artist-a"),
				func() listens.Record {
					record := listen(inWindow+1, "track-a", 100000, "artist-a")
					record.MediaServerID = "other-server"
					record.DedupeKey = "ms:other-server:track-a"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{
				func() stats.Artist {
					other := artist("artist-a", 1, 100000)
					other.MediaServerID = "other-server"

					return other
				}(),
				artist("artist-a", 1, 100000),
			},
		},
		"ReturnsAtMostLimit": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 1),
			expected:    []stats.Artist{artist("artist-a", 2, 200000)},
		},
		"ReturnsEmptyWhenNoListens": {
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Artist{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			userID := storeListens(t, s, "test-user", tc.userListens)
			storeListens(t, s, "other-user", tc.otherListens)

			actual, err := s.TopArtists(t.Context(), userID, tc.query)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestTopPlaylists(t *testing.T) {
	t.Parallel()

	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	inWindow := from.Unix() + 3600

	listen := func(listenedAt int64, itemID, playlistID string, playedMs int64) listens.Record {
		return listens.Record{
			ListenedAt:            listenedAt,
			ArtistName:            "Test Artist",
			TrackName:             "Test Track",
			DurationPlayedMs:      playedMs,
			MediaServer:           "jellyfin",
			MediaServerID:         "test-server",
			MediaServerItemID:     itemID,
			MediaServerPlaylistID: playlistID,
			DedupeKey:             "ms:test-server:" + itemID,
		}
	}
	playlist := func(playlistID string, listenCount, listenedMs int64) stats.Playlist {
		return stats.Playlist{
			MediaServerID: "test-server",
			PlaylistID:    playlistID,
			ListenCount:   listenCount,
			ListenedMs:    listenedMs,
		}
	}
	query := func(orderBy stats.OrderBy, limit int64) stats.Query {
		return stats.Query{From: from, To: to, Limit: limit, OrderBy: orderBy}
	}
	// twoShortOneLong has playlist-a played twice for 100s and playlist-b once for 300s.
	twoShortOneLong := []listens.Record{
		listen(inWindow, "track-a", "playlist-a", 100000),
		listen(inWindow+1, "track-b", "playlist-a", 100000),
		listen(inWindow+2, "track-c", "playlist-b", 300000),
	}

	testCases := map[string]struct {
		userListens  []listens.Record
		otherListens []listens.Record
		query        stats.Query
		expected     []stats.Playlist
	}{
		"RanksByListenCount": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{
				playlist("playlist-a", 2, 200000),
				playlist("playlist-b", 1, 300000),
			},
		},
		"RanksByListenedMs": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenedMs, 10),
			expected: []stats.Playlist{
				playlist("playlist-b", 1, 300000),
				playlist("playlist-a", 2, 200000),
			},
		},
		"BreaksListenCountTiesOnListenedMsThenPlaylistID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", "playlist-c", 200000),
				listen(inWindow+1, "track-a", "playlist-a", 100000),
				listen(inWindow+2, "track-b", "playlist-b", 200000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{
				playlist("playlist-b", 1, 200000),
				playlist("playlist-c", 1, 200000),
				playlist("playlist-a", 1, 100000),
			},
		},
		"BreaksListenedMsTiesOnListenCountThenPlaylistID": {
			userListens: []listens.Record{
				listen(inWindow, "track-c", "playlist-c", 200000),
				listen(inWindow+1, "track-a", "playlist-a", 100000),
				listen(inWindow+2, "track-a", "playlist-a", 100000),
				listen(inWindow+3, "track-b", "playlist-b", 200000),
			},
			query: query(stats.OrderByListenedMs, 10),
			expected: []stats.Playlist{
				playlist("playlist-a", 2, 200000),
				playlist("playlist-b", 1, 200000),
				playlist("playlist-c", 1, 200000),
			},
		},
		"IncludesFromAndExcludesTo": {
			userListens: []listens.Record{
				listen(from.Unix()-1, "track-a", "before-from", 100000),
				listen(from.Unix(), "track-b", "at-from", 100000),
				listen(to.Unix()-1, "track-c", "before-to", 100000),
				listen(to.Unix(), "track-d", "at-to", 100000),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{
				playlist("at-from", 1, 100000),
				playlist("before-to", 1, 100000),
			},
		},
		"LeavesOutOtherUsersListens": {
			userListens: []listens.Record{listen(inWindow, "track-a", "playlist-a", 100000)},
			otherListens: []listens.Record{
				listen(inWindow, "track-b", "playlist-b", 100000),
				listen(inWindow+1, "track-b", "playlist-b", 100000),
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{playlist("playlist-a", 1, 100000)},
		},
		"LeavesOutListensWithoutMediaServerOrPlaylistIDs": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", "playlist-a", 100000),
				listen(inWindow+1, "track-b", "", 100000),
				{
					ListenedAt:            inWindow + 2,
					ArtistName:            "Test Artist",
					TrackName:             "Test Track",
					MediaServerPlaylistID: "playlist-c",
					DedupeKey:             "name:test artist␟test track",
				},
			},
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{playlist("playlist-a", 1, 100000)},
		},
		"SeparatesSamePlaylistIDOnTwoServers": {
			userListens: []listens.Record{
				listen(inWindow, "track-a", "playlist-a", 100000),
				func() listens.Record {
					record := listen(inWindow+1, "track-a", "playlist-a", 100000)
					record.MediaServerID = "other-server"
					record.DedupeKey = "ms:other-server:track-a"

					return record
				}(),
			},
			query: query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{
				func() stats.Playlist {
					other := playlist("playlist-a", 1, 100000)
					other.MediaServerID = "other-server"

					return other
				}(),
				playlist("playlist-a", 1, 100000),
			},
		},
		"ReturnsAtMostLimit": {
			userListens: twoShortOneLong,
			query:       query(stats.OrderByListenCount, 1),
			expected:    []stats.Playlist{playlist("playlist-a", 2, 200000)},
		},
		"ReturnsEmptyWhenNoListens": {
			query:    query(stats.OrderByListenCount, 10),
			expected: []stats.Playlist{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			userID := storeListens(t, s, "test-user", tc.userListens)
			storeListens(t, s, "other-user", tc.otherListens)

			actual, err := s.TopPlaylists(t.Context(), userID, tc.query)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestListens(t *testing.T) {
	t.Parallel()

	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	inWindow := from.Unix() + 3600

	listen := func(listenedAt int64, itemID string) listens.Record {
		return listens.Record{
			ListenedAt:            listenedAt,
			ArtistName:            "Test Artist",
			TrackName:             "Test Track",
			ReleaseName:           "Test Album",
			DurationPlayedMs:      100000,
			MediaServer:           "jellyfin",
			MediaServerID:         "test-server",
			MediaServerItemID:     itemID,
			MediaServerAlbumID:    "album-a",
			MediaServerPlaylistID: "playlist-a",
			Artists: []listens.Artist{
				{Kind: listens.ArtistKindMediaServer, ID: "artist-a"},
			},
			DedupeKey: "ms:test-server:" + itemID,
		}
	}
	stored := func(listenedAt int64, trackID string) stats.Listen {
		return stats.Listen{
			ListenedAt:    time.Unix(listenedAt, 0).UTC(),
			MediaServerID: "test-server",
			TrackID:       trackID,
			TrackName:     "Test Track",
			ArtistName:    "Test Artist",
			ArtistIDs:     []string{"artist-a"},
			AlbumID:       new("album-a"),
			AlbumName:     new("Test Album"),
			PlaylistID:    new("playlist-a"),
			ListenedMs:    new(int64(100000)),
		}
	}
	query := func(orderBy stats.ListenOrder, limit int64) stats.ListensQuery {
		return stats.ListensQuery{From: from, To: to, Limit: limit, OrderBy: orderBy}
	}
	threeListens := []listens.Record{
		listen(inWindow, "track-a"),
		listen(inWindow+1, "track-b"),
		listen(inWindow+2, "track-c"),
	}
	// sameSecond has two listens at the same second, track-b stored before track-a.
	sameSecond := []listens.Record{
		listen(inWindow, "track-b"),
		listen(inWindow, "track-a"),
	}

	testCases := map[string]struct {
		userListens  []listens.Record
		otherListens []listens.Record
		query        stats.ListensQuery
		expected     []stats.Listen
	}{
		"ListsNewestFirst": {
			userListens: threeListens,
			query:       query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{
				stored(inWindow+2, "track-c"),
				stored(inWindow+1, "track-b"),
				stored(inWindow, "track-a"),
			},
		},
		"ListsOldestFirst": {
			userListens: threeListens,
			query:       query(stats.ListenOrderOldest, 10),
			expected: []stats.Listen{
				stored(inWindow, "track-a"),
				stored(inWindow+1, "track-b"),
				stored(inWindow+2, "track-c"),
			},
		},
		"ListsSameSecondListensLastStoredFirstWhenNewestFirst": {
			userListens: sameSecond,
			query:       query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{
				stored(inWindow, "track-a"),
				stored(inWindow, "track-b"),
			},
		},
		"ListsSameSecondListensFirstStoredFirstWhenOldestFirst": {
			userListens: sameSecond,
			query:       query(stats.ListenOrderOldest, 10),
			expected: []stats.Listen{
				stored(inWindow, "track-b"),
				stored(inWindow, "track-a"),
			},
		},
		"IncludesFromAndExcludesTo": {
			userListens: []listens.Record{
				listen(from.Unix()-1, "before-from"),
				listen(from.Unix(), "at-from"),
				listen(to.Unix()-1, "before-to"),
				listen(to.Unix(), "at-to"),
			},
			query: query(stats.ListenOrderOldest, 10),
			expected: []stats.Listen{
				stored(from.Unix(), "at-from"),
				stored(to.Unix()-1, "before-to"),
			},
		},
		"LeavesOutOtherUsersListens": {
			userListens:  []listens.Record{listen(inWindow, "track-a")},
			otherListens: []listens.Record{listen(inWindow+1, "track-b")},
			query:        query(stats.ListenOrderNewest, 10),
			expected:     []stats.Listen{stored(inWindow, "track-a")},
		},
		"LeavesOutListensWithoutMediaServerIDs": {
			userListens: []listens.Record{
				listen(inWindow, "track-a"),
				{
					ListenedAt: inWindow + 1,
					ArtistName: "Test Artist",
					TrackName:  "Test Track",
					DedupeKey:  "name:test artist␟test track",
				},
				{
					ListenedAt:    inWindow + 2,
					ArtistName:    "Test Artist",
					TrackName:     "Test Track",
					MediaServerID: "test-server",
					DedupeKey:     "name:test artist␟test track",
				},
			},
			query:    query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{stored(inWindow, "track-a")},
		},
		"ReturnsOnlyTrackArtistIDs": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow, "track-a")
					record.Artists = append(
						record.Artists,
						listens.Artist{
							Kind: listens.ArtistKindMediaServerAlbum,
							ID:   "album-artist",
						},
						listens.Artist{
							Kind: listens.ArtistKindMusicBrainz,
							ID:   "musicbrainz-artist",
						},
					)

					return record
				}(),
			},
			query:    query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{stored(inWindow, "track-a")},
		},
		"ReturnsNoArtistIDsWhenNoneSent": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow, "track-a")
					record.Artists = nil

					return record
				}(),
			},
			query: query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{
				func() stats.Listen {
					listen := stored(inWindow, "track-a")
					listen.ArtistIDs = []string{}

					return listen
				}(),
			},
		},
		"ReturnsNilForValuesNotSent": {
			userListens: []listens.Record{
				func() listens.Record {
					record := listen(inWindow, "track-a")
					record.ReleaseName = ""
					record.MediaServerAlbumID = ""
					record.MediaServerPlaylistID = ""
					record.DurationPlayedMs = 0

					return record
				}(),
			},
			query: query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{{
				ListenedAt:    time.Unix(inWindow, 0).UTC(),
				MediaServerID: "test-server",
				TrackID:       "track-a",
				TrackName:     "Test Track",
				ArtistName:    "Test Artist",
				ArtistIDs:     []string{"artist-a"},
			}},
		},
		"ReturnsAtMostLimit": {
			userListens: threeListens,
			query:       query(stats.ListenOrderOldest, 1),
			expected:    []stats.Listen{stored(inWindow, "track-a")},
		},
		"ReturnsEmptyWhenNoListens": {
			query:    query(stats.ListenOrderNewest, 10),
			expected: []stats.Listen{},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			userID := storeListens(t, s, "test-user", tc.userListens)
			storeListens(t, s, "other-user", tc.otherListens)

			actual, err := s.Listens(t.Context(), userID, tc.query)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

// BenchmarkStats times each stats query against a heavy listener: 10 years of 150 listens a
// day, mixed in with a second user's listens. Run it with make bench and compare it with the
// budget: a month under 20 ms and a year under 100 ms.
func BenchmarkStats(b *testing.B) {
	start := time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC)
	november := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	december := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	year := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := store.Open(b.Context(), filepath.Join(b.TempDir(), "bench.db"))
	require.NoError(b, err)
	b.Cleanup(func() { _ = s.Close() })

	userID := seedListens(b, s, "test-user", 1, start, end)
	seedListens(b, s, "other-user", 2, start, end)

	queries := []benchmarkQuery{
		{
			"month/listenCount",
			stats.Query{
				From:    november,
				To:      december,
				Limit:   100,
				OrderBy: stats.OrderByListenCount,
			},
		},
		{
			"month/listenedMs",
			stats.Query{From: november, To: december, Limit: 100, OrderBy: stats.OrderByListenedMs},
		},
		{
			"year/listenCount",
			stats.Query{From: year, To: end, Limit: 100, OrderBy: stats.OrderByListenCount},
		},
		{
			"year/listenedMs",
			stats.Query{From: year, To: end, Limit: 100, OrderBy: stats.OrderByListenedMs},
		},
		{
			"all_time/listenCount",
			stats.Query{From: start, To: end, Limit: 100, OrderBy: stats.OrderByListenCount},
		},
		{
			"all_time/listenedMs",
			stats.Query{From: start, To: end, Limit: 100, OrderBy: stats.OrderByListenedMs},
		},
	}

	for _, query := range queries {
		b.Run("albums/"+query.name, func(b *testing.B) {
			for b.Loop() {
				_, err := s.TopAlbums(b.Context(), userID, query.query)
				require.NoError(b, err)
			}
		})
	}

	for _, query := range queries {
		b.Run("artists/"+query.name, func(b *testing.B) {
			for b.Loop() {
				_, err := s.TopArtists(b.Context(), userID, query.query)
				require.NoError(b, err)
			}
		})
	}

	for _, query := range queries {
		b.Run("playlists/"+query.name, func(b *testing.B) {
			for b.Loop() {
				_, err := s.TopPlaylists(b.Context(), userID, query.query)
				require.NoError(b, err)
			}
		})
	}

	for _, query := range queries {
		b.Run("tracks/"+query.name, func(b *testing.B) {
			for b.Loop() {
				_, err := s.TopTracks(b.Context(), userID, query.query)
				require.NoError(b, err)
			}
		})
	}

	listensQueries := []listensBenchmarkQuery{
		{
			"month/newest",
			stats.ListensQuery{
				From:    november,
				To:      december,
				Limit:   100,
				OrderBy: stats.ListenOrderNewest,
			},
		},
		{
			"all_time/newest",
			stats.ListensQuery{From: start, To: end, Limit: 100, OrderBy: stats.ListenOrderNewest},
		},
		{
			"all_time/oldest",
			stats.ListensQuery{From: start, To: end, Limit: 1, OrderBy: stats.ListenOrderOldest},
		},
	}

	for _, query := range listensQueries {
		b.Run("listens/"+query.name, func(b *testing.B) {
			for b.Loop() {
				_, err := s.Listens(b.Context(), userID, query.query)
				require.NoError(b, err)
			}
		})
	}
}

type benchmarkQuery struct {
	name  string
	query stats.Query
}

type listensBenchmarkQuery struct {
	name  string
	query stats.ListensQuery
}

// seedListens stores 150 listens a day from start to end for the user, through the same path
// as a real import, and returns the user's id. Track popularity follows a Zipf distribution,
// so a few tracks get most of the listens, as in a real library.
func seedListens(
	b *testing.B,
	s *store.Store,
	username string,
	seed uint64,
	start, end time.Time,
) int64 {
	b.Helper()

	const (
		listensPerDay = 150
		tracks        = 20000
		batchSize     = 1000
	)

	hash := []byte("hash-" + username)
	require.NoError(b, s.StoreToken(b.Context(), username, "test-device", hash))

	verified, err := s.TokenForHash(b.Context(), hash)
	require.NoError(b, err)

	random := rand.New(rand.NewPCG(seed, seed)) //nolint:gosec // repeatable benchmark data
	popularity := rand.NewZipf(random, 1.1, 1, tracks-1)
	gap := int64(24 * time.Hour / time.Second / listensPerDay)
	batch := make([]listens.Record, 0, batchSize)

	for listenedAt := start.Unix(); listenedAt < end.Unix(); listenedAt += gap {
		trackNumber := popularity.Uint64()
		itemID := fmt.Sprintf("track-%d", trackNumber)

		record := listens.Record{
			ListenedAt:         listenedAt,
			ArtistName:         fmt.Sprintf("Artist %d", trackNumber/20),
			TrackName:          fmt.Sprintf("Track %d", trackNumber),
			ReleaseName:        fmt.Sprintf("Album %d", trackNumber/10),
			DurationMs:         240000,
			DurationPlayedMs:   int64(150000 + trackNumber%90*1000),
			MediaServer:        "jellyfin",
			MediaServerID:      "test-server",
			MediaServerItemID:  itemID,
			MediaServerAlbumID: fmt.Sprintf("album-%d", trackNumber/10),
			Artists: []listens.Artist{{
				Kind: listens.ArtistKindMediaServer,
				ID:   fmt.Sprintf("artist-%d", trackNumber/20),
			}},
			DedupeKey: "ms:test-server:" + itemID,
		}

		if random.IntN(10) < 3 {
			record.MediaServerPlaylistID = fmt.Sprintf("playlist-%d", trackNumber%50)
		}

		if trackNumber%7 == 0 {
			record.Artists = append(record.Artists, listens.Artist{
				Kind: listens.ArtistKindMediaServer,
				ID:   fmt.Sprintf("featured-%d", trackNumber%300),
			})
		}

		batch = append(batch, record)
		if len(batch) == batchSize {
			require.NoError(
				b,
				s.StoreListens(b.Context(), verified.UserID, verified.TokenID, batch),
			)
			batch = batch[:0]
		}
	}

	require.NoError(b, s.StoreListens(b.Context(), verified.UserID, verified.TokenID, batch))

	return verified.UserID
}

// storeListens issues a token for the user, stores the records as theirs and returns the
// user's id.
func storeListens(
	t *testing.T,
	s *store.Store,
	username string,
	records []listens.Record,
) int64 {
	t.Helper()

	hash := []byte("hash-" + username)
	require.NoError(t, s.StoreToken(t.Context(), username, "test-device", hash))

	verified, err := s.TokenForHash(t.Context(), hash)
	require.NoError(t, err)

	require.NoError(t, s.StoreListens(t.Context(), verified.UserID, verified.TokenID, records))

	return verified.UserID
}
