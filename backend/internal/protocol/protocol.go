package protocol

import (
	"sort"
	"strings"
)

const (
	AlgClientECDSA = "client-ecdsa-p256-sha256"
	AlgSessionHMAC = "session-hmac-sha256"
	AlgServerECDSA = "server-ecdsa-p256-sha256"
	RequestDomain  = "IQ-REQ-V1"
	ResponseDomain = "IQ-RESP-V1"
)

func RequestCanonical(alg, method, host, path, canonicalQuery, timestamp, nonce, sessionID, bodyHash string) string {
	return strings.Join([]string{
		RequestDomain,
		alg,
		strings.ToUpper(method),
		strings.ToLower(host),
		path,
		canonicalQuery,
		timestamp,
		nonce,
		sessionID,
		bodyHash,
	}, "\n")
}

func ResponseCanonical(alg string, status int, timestamp, nonce, requestNonce, bodyHash string) string {
	return strings.Join([]string{
		ResponseDomain,
		alg,
		itoa(status),
		timestamp,
		nonce,
		requestNonce,
		bodyHash,
	}, "\n")
}

func CanonicalQuery(raw string) string {
	raw = strings.TrimPrefix(raw, "?")
	if raw == "" {
		return ""
	}
	parts := make([]string, 0)
	for _, part := range strings.Split(raw, "&") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, "&")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
