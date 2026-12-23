package types_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/algorand/go-algorand-sdk/v2/crypto"
	"github.com/algorand/go-algorand-sdk/v2/encoding/msgpack"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// TestFnet6SchemesMatchTheNode reads a transaction signed with each scheme
// fnet6 enables, and one signed by a LogicSig delegated with k1. dt-algorand's
// fnet6 branch encoded them, and accepts their signatures under fnet6.
func TestFnet6SchemesMatchTheNode(t *testing.T) {
	data, err := os.ReadFile("testdata/dt_sigschemes.json")
	require.NoError(t, err)
	var samples []struct {
		Name    string
		Stxn    []byte
		Txid    string
		Address string
	}
	require.NoError(t, json.Unmarshal(data, &samples))
	require.Len(t, samples, 9)
	for _, s := range samples {
		t.Run(s.Name, func(t *testing.T) {
			var stxn types.SignedTxn
			require.NoError(t, msgpack.Decode(s.Stxn, &stxn))
			require.Equal(t, s.Stxn, msgpack.Encode(stxn))
			require.Equal(t, s.Txid, crypto.GetTxID(stxn.Txn))
			sig := stxn.PQsig
			if sig.Blank() {
				sig = stxn.Lsig.PQsig
			}
			require.Equal(t, s.Name[:2], string(sig.Scheme[:]))
			require.Equal(t, s.Address, crypto.PQAddressFromSig(sig).String())
		})
	}
}
