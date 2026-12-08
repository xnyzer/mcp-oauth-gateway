package keys

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVerificationKeyFor(t *testing.T) {
	m := newTestManager(t, Config{Alg: AlgRS256})
	active := m.Active()

	t.Run("the active kid with its alg selects the active key", func(t *testing.T) {
		pub, err := verificationKeyFor(m.VerificationKey, active.Kid, string(AlgRS256))
		require.NoError(t, err)
		require.Equal(t, active.Key.Public(), pub)
	})

	t.Run("an unknown kid is refused", func(t *testing.T) {
		_, err := verificationKeyFor(m.VerificationKey, "unknown", string(AlgRS256))
		require.ErrorIs(t, err, errUnknownSigningKey)
	})

	t.Run("a missing kid is refused", func(t *testing.T) {
		_, err := verificationKeyFor(m.VerificationKey, "", string(AlgRS256))
		require.ErrorIs(t, err, errUnknownSigningKey)
	})

	t.Run("an alg other than the key's is refused", func(t *testing.T) {
		_, err := verificationKeyFor(m.VerificationKey, active.Kid, string(AlgES256))
		require.ErrorIs(t, err, errAlgorithmMismatch)
	})
}
