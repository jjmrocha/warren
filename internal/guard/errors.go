package guard

import "errors"

var (
	ErrToolCallRejected = errors.New("rejected by warren: the call breaks the session rules")
	ErrToolCallTooLarge = errors.New("rejected by warren: the call is too big")
)
