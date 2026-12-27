package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	sessionID  = "4th2w29y76ozr1zthqah9dbnm"
	resumeFlag = "-resume"
	debugFlag  = "-debug"
)

func TestParse(t *testing.T) {
	cases := map[string]struct {
		args     []string
		expected Args
	}{
		"nothing":                {args: nil, expected: Args{}},
		"resume":                 {args: []string{resumeFlag, sessionID}, expected: Args{SessionID: sessionID}},
		"resume with equals":     {args: []string{"-resume=" + sessionID}, expected: Args{SessionID: sessionID}},
		"resume with two dashes": {args: []string{"--resume", sessionID}, expected: Args{SessionID: sessionID}},
		"debug":                  {args: []string{debugFlag}, expected: Args{Debug: true}},
		"debug before resume":    {args: []string{debugFlag, resumeFlag, sessionID}, expected: Args{SessionID: sessionID, Debug: true}},
		"debug after resume":     {args: []string{resumeFlag, sessionID, debugFlag}, expected: Args{SessionID: sessionID, Debug: true}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// when
			result := Parse(tc.args)
			// then
			assert.Equal(t, &tc.expected, result)
		})
	}
}
