package common

import "errors"

// CrossProtocolConversionDisabled is returned when an adaptor would rewrite a
// request into a different protocol family. Channel selection already excludes
// those adaptors; this stops a pinned or retried request from converting anyway.
func CrossProtocolConversionDisabled() error {
	return errors.New("cross-protocol conversion is disabled")
}
