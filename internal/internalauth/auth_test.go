package internalauth

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupInternalAuthTestSecrets(t *testing.T, internalSecret string, sessionExplicit bool, sessionSecret string) {
	t.Helper()
	prevInternal := common.InternalAPISecret
	prevExplicit := common.SessionSecretExplicit
	prevSession := common.SessionSecret
	prevRedis := common.RedisEnabled
	t.Cleanup(func() {
		common.InternalAPISecret = prevInternal
		common.SessionSecretExplicit = prevExplicit
		common.SessionSecret = prevSession
		common.RedisEnabled = prevRedis
		nonceMu.Lock()
		nonceStore = make(map[string]time.Time)
		nonceMu.Unlock()
	})
	common.InternalAPISecret = internalSecret
	common.SessionSecretExplicit = sessionExplicit
	common.SessionSecret = sessionSecret
	common.RedisEnabled = false
}

func TestResolveSecret(t *testing.T) {
	t.Run("unconfigured fails closed even with random session secret", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "", false, "random-per-process-uuid")
		_, err := ResolveSecret()
		require.ErrorIs(t, err, ErrInternalAuthUnconfigured)
	})

	t.Run("explicit session secret derives deterministic key", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "", true, "shared-explicit-session-secret")
		first, err := ResolveSecret()
		require.NoError(t, err)
		second, err := ResolveSecret()
		require.NoError(t, err)
		assert.Equal(t, first, second)
		assert.NotEqual(t, []byte("shared-explicit-session-secret"), first)
	})

	t.Run("explicit internal secret takes precedence", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "dedicated-internal-secret", true, "shared-explicit-session-secret")
		secret, err := ResolveSecret()
		require.NoError(t, err)
		assert.Equal(t, []byte("dedicated-internal-secret"), secret)
	})
}

func TestSignAndVerifyRequest(t *testing.T) {
	setupInternalAuthTestSecrets(t, "test-internal-secret-123", false, "")
	body := []byte(`{"mode":"manual","manual":{"channel_id":1,"test_user_id":1}}`)

	req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
	require.NoError(t, SignRequest(req, body))

	now := time.Now()
	require.NoError(t, VerifyRequest(req, body, now))

	// Replay with the same nonce must fail.
	err := VerifyRequest(req, body, now)
	require.ErrorIs(t, err, ErrInternalAuthInvalid)
}

func TestVerifyRequestRejectsTamperingSkewAndWrongSecret(t *testing.T) {
	body := []byte(`{"mode":"manual"}`)

	t.Run("tampered body", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "secret-a", false, "")
		req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
		require.NoError(t, SignRequest(req, body))

		err := VerifyRequest(req, []byte(`{"mode":"tampered"}`), time.Now())
		require.ErrorIs(t, err, ErrInternalAuthInvalid)
	})

	t.Run("tampered path", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "secret-a", false, "")
		req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
		require.NoError(t, SignRequest(req, body))
		req.URL.Path = "/api/internal/channel/other"

		err := VerifyRequest(req, body, time.Now())
		require.ErrorIs(t, err, ErrInternalAuthInvalid)
	})

	t.Run("wrong secret", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "secret-a", false, "")
		req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
		require.NoError(t, SignRequest(req, body))

		common.InternalAPISecret = "secret-b"
		err := VerifyRequest(req, body, time.Now())
		require.ErrorIs(t, err, ErrInternalAuthInvalid)
	})

	t.Run("expired timestamp", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "secret-a", false, "")
		req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
		require.NoError(t, SignRequest(req, body))

		ts, err := strconv.ParseInt(req.Header.Get(HeaderTimestamp), 10, 64)
		require.NoError(t, err)
		err = VerifyRequest(req, body, time.Unix(ts, 0).Add(MaxClockSkew+time.Second))
		require.ErrorIs(t, err, ErrInternalAuthInvalid)
	})

	t.Run("missing headers", func(t *testing.T) {
		setupInternalAuthTestSecrets(t, "secret-a", false, "")
		req := httptest.NewRequest(http.MethodPost, "/api/internal/channel/test", bytes.NewReader(body))
		err := VerifyRequest(req, body, time.Now())
		require.ErrorIs(t, err, ErrInternalAuthInvalid)
	})
}
