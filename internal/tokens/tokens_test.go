package tokens_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/tokens"
	"github.com/tx3stn/atolla-stats/internal/tokens/tokenstest"
)

var errStore = errors.New("store failed")

func TestServiceIssue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		username            string
		deviceName          string
		repo                func(t *testing.T) *tokenstest.MockRepository
		expected            tokens.Issued
		expectedTokenLength int
		expectedError       error
	}{
		"ReturnsIssuedWhenValid": {
			username:   "test-user",
			deviceName: "Test User's Phone",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					StoreToken(mock.Anything, "test-user", "Test User's Phone", mock.Anything).
					Return(nil).
					Once()

				return m
			},
			expected: tokens.Issued{
				Username:   "test-user",
				DeviceName: "Test User's Phone",
			},
			expectedTokenLength: 64,
		},
		"ReturnsLowercaseUsernameWhenUsernameHasCapitals": {
			username:   "Test-User",
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					StoreToken(mock.Anything, "test-user", "test-device", mock.Anything).
					Return(nil).
					Once()

				return m
			},
			expected:            tokens.Issued{Username: "test-user", DeviceName: "test-device"},
			expectedTokenLength: 64,
		},
		"ReturnsErrorWhenUsernameEmpty": {
			username:   "",
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidUsername,
		},
		"ReturnsErrorWhenUsernameHasSpace": {
			username:   "test user",
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidUsername,
		},
		"ReturnsErrorWhenUsernameLowercasesToASCII": {
			username:   "Kelvin",
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidUsername,
		},
		"ReturnsErrorWhenUsernameTooLong": {
			username:   strings.Repeat("a", 65),
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidUsername,
		},
		"ReturnsErrorWhenDeviceNameHasSlash": {
			username:   "test-user",
			deviceName: "test/device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidDeviceName,
		},
		"ReturnsErrorWhenDeviceNameTooLong": {
			username:   "test-user",
			deviceName: strings.Repeat("a", 65),
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrInvalidDeviceName,
		},
		"ReturnsErrorWhenRepositoryFails": {
			username:   "test-user",
			deviceName: "test-device",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					StoreToken(mock.Anything, "test-user", "test-device", mock.Anything).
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

			actual, err := tokens.NewService(tc.repo(t)).
				Issue(t.Context(), tc.username, tc.deviceName)
			require.ErrorIs(t, err, tc.expectedError)
			assert.Len(t, actual.Token, tc.expectedTokenLength)

			actual.Token = ""
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestServiceIssueStoresTokenHash(t *testing.T) {
	t.Parallel()

	var stored []byte

	repo := tokenstest.NewMockRepository(t)
	repo.EXPECT().
		StoreToken(mock.Anything, "test-user", "test-device", mock.Anything).
		Run(func(_ context.Context, _, _ string, hash []byte) { stored = hash }).
		Return(nil).
		Once()

	issued, err := tokens.NewService(repo).Issue(t.Context(), "test-user", "test-device")
	require.NoError(t, err)

	expected := sha256.Sum256([]byte(issued.Token))
	assert.Equal(t, expected[:], stored)
}

func TestServiceVerify(t *testing.T) {
	t.Parallel()

	hash := sha256.Sum256([]byte("test-token"))

	testCases := map[string]struct {
		token         string
		repo          func(t *testing.T) *tokenstest.MockRepository
		expected      tokens.Verified
		expectedError error
	}{
		"ReturnsVerifiedWhenTokenKnown": {
			token: "test-token",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					TokenForHash(mock.Anything, hash[:]).
					Return(tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}, nil).
					Once()

				return m
			},
			expected: tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"},
		},
		"ReturnsErrorWhenTokenEmpty": {
			token: "",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				return tokenstest.NewMockRepository(t)
			},
			expectedError: tokens.ErrMissingToken,
		},
		"ReturnsErrorWhenTokenUnknown": {
			token: "test-token",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					TokenForHash(mock.Anything, hash[:]).
					Return(tokens.Verified{}, tokens.ErrUnknownToken).
					Once()

				return m
			},
			expectedError: tokens.ErrUnknownToken,
		},
		"ReturnsErrorWhenRepositoryFails": {
			token: "test-token",
			repo: func(t *testing.T) *tokenstest.MockRepository {
				t.Helper()

				m := tokenstest.NewMockRepository(t)
				m.EXPECT().
					TokenForHash(mock.Anything, hash[:]).
					Return(tokens.Verified{}, errStore).
					Once()

				return m
			},
			expectedError: errStore,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := tokens.NewService(tc.repo(t)).Verify(t.Context(), tc.token)
			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
