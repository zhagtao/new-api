package internalauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
)

const (
	HeaderTimestamp = "X-Internal-Timestamp"
	HeaderNonce     = "X-Internal-Nonce"
	HeaderSignature = "X-Internal-Signature"

	MaxClockSkew = 60 * time.Second
	NonceTTL     = 120 * time.Second
	MaxBodyBytes = 1 << 20 // 1 MiB

	domainSeparationContext = "new-api:internal-api:v1"
	maxInMemoryNonces       = 10000
	nonceByteLength         = 16
)

var (
	ErrInternalAuthUnconfigured = errors.New("internal plane authentication secret is not configured")
	ErrInternalAuthInvalid      = errors.New("invalid internal plane authentication")
)

var (
	nonceMu    sync.Mutex
	nonceStore = make(map[string]time.Time)
)

// ResolveSecret returns the shared HMAC secret used for control-plane to
// data-plane internal calls, failing closed when neither INTERNAL_API_SECRET
// nor an explicit SESSION_SECRET is configured.
func ResolveSecret() ([]byte, error) {
	if secret := strings.TrimSpace(common.InternalAPISecret); secret != "" {
		return []byte(secret), nil
	}
	if common.SessionSecretExplicit && common.SessionSecret != "" {
		mac := hmac.New(sha256.New, []byte(common.SessionSecret))
		_, _ = mac.Write([]byte(domainSeparationContext))
		return mac.Sum(nil), nil
	}
	return nil, ErrInternalAuthUnconfigured
}

// SignRequest attaches timestamp, nonce, and HMAC-SHA256 signature headers to req.
func SignRequest(req *http.Request, body []byte) error {
	if req == nil || req.URL == nil {
		return ErrInternalAuthInvalid
	}
	secret, err := ResolveSecret()
	if err != nil {
		return err
	}
	nonce, err := generateNonce()
	if err != nil {
		return err
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := computeSignature(secret, req.Method, req.URL.Path, timestamp, nonce, body)
	req.Header.Set(HeaderTimestamp, timestamp)
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSignature, signature)
	return nil
}

// VerifyRequest validates the timestamp skew, HMAC-SHA256 signature, and single-use
// nonce of an incoming internal plane request.
func VerifyRequest(req *http.Request, body []byte, now time.Time) error {
	if req == nil || req.URL == nil {
		return ErrInternalAuthInvalid
	}
	secret, err := ResolveSecret()
	if err != nil {
		return err
	}

	timestamp := strings.TrimSpace(req.Header.Get(HeaderTimestamp))
	nonce := strings.TrimSpace(req.Header.Get(HeaderNonce))
	signatureHex := strings.TrimSpace(req.Header.Get(HeaderSignature))
	if timestamp == "" || !isValidNonce(nonce) || signatureHex == "" {
		return ErrInternalAuthInvalid
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrInternalAuthInvalid
	}
	skew := now.Unix() - ts
	if skew < 0 {
		skew = -skew
	}
	if skew > int64(MaxClockSkew.Seconds()) {
		return ErrInternalAuthInvalid
	}

	providedSig, err := hex.DecodeString(signatureHex)
	if err != nil || len(providedSig) != sha256.Size {
		return ErrInternalAuthInvalid
	}
	expectedSigHex := computeSignature(secret, req.Method, req.URL.Path, timestamp, nonce, body)
	expectedSig, err := hex.DecodeString(expectedSigHex)
	if err != nil {
		return ErrInternalAuthInvalid
	}
	if !hmac.Equal(providedSig, expectedSig) {
		return ErrInternalAuthInvalid
	}

	if !consumeNonce(req.Context(), nonce, now) {
		return ErrInternalAuthInvalid
	}
	return nil
}

func computeSignature(secret []byte, method, path, timestamp, nonce string, body []byte) string {
	bodyHash := sha256.Sum256(body)
	canonical := method + "\n" + path + "\n" + timestamp + "\n" + nonce + "\n" + hex.EncodeToString(bodyHash[:])
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateNonce() (string, error) {
	buf := make([]byte, nonceByteLength)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func isValidNonce(nonce string) bool {
	if len(nonce) < 16 || len(nonce) > 128 || len(nonce)%2 != 0 {
		return false
	}
	for i := range len(nonce) {
		c := nonce[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

func consumeNonce(ctx context.Context, nonce string, now time.Time) bool {
	if common.RedisEnabled && common.RDB != nil {
		if ctx == nil {
			ctx = context.Background()
		}
		ok, err := common.RDB.SetNX(ctx, "internal_nonce:"+nonce, "1", NonceTTL).Result()
		if err != nil || !ok {
			return false
		}
		return true
	}

	nonceMu.Lock()
	defer nonceMu.Unlock()
	for k, exp := range nonceStore {
		if !exp.After(now) {
			delete(nonceStore, k)
		}
	}
	if exp, exists := nonceStore[nonce]; exists && exp.After(now) {
		return false
	}
	if len(nonceStore) >= maxInMemoryNonces {
		return false
	}
	nonceStore[nonce] = now.Add(NonceTTL)
	return true
}
