package guard

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstraints(t *testing.T) {
	t.Run("names the folder, remote changes and secrets", func(t *testing.T) {
		// when
		result := Constraints(testFolder)
		// then
		require.Len(t, result, 3)
		assert.Contains(t, result[0], testFolder)
		assert.Contains(t, result[1], "orders or trades")
		assert.Contains(t, result[2], "secrets")
	})
}
