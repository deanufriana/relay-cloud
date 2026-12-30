package dto

import "time"

// The API emits exactly two timestamp formats: full RFC 3339 for instants, and a plain
// calendar date for business dates. Handlers format explicitly rather than letting
// encoding/json/v2 decide, so every timestamp in a response looks identical.
const (
	rfc3339         = time.RFC3339
	rfc3339DateOnly = time.DateOnly
)
