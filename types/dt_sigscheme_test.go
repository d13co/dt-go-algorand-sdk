package types_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/algorand/go-algorand-sdk/v2/encoding/msgpack"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

func TestFnet6SchemesRoundTrip(t *testing.T) {
	for _, scheme := range []string{"f5", "ed", "m4", "m6", "m8", "k1", "r1", "ls"} {
		in := types.SignedTxn{
			Txn: types.Transaction{Type: types.PaymentTx},
			PQsig: types.PQSig{
				Scheme:    types.PQScheme{scheme[0], scheme[1]},
				PublicKey: bytes.Repeat([]byte{2}, 2592),
				Signature: bytes.Repeat([]byte{3}, 4627),
			},
		}
		encoded := msgpack.Encode(in)
		var out types.SignedTxn
		require.NoError(t, msgpack.Decode(encoded, &out), scheme)
		require.Equal(t, in, out, scheme)
		require.Equal(t, encoded, msgpack.Encode(out), scheme)
	}
}
