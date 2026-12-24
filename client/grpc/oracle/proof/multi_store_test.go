package proof_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/crypto/tmhash"

	ics23 "github.com/cosmos/ics23/go"

	storetypes "cosmossdk.io/store/types"

	"github.com/cosmos/cosmos-sdk/testutil"

	"github.com/bandprotocol/chain/v3/client/grpc/oracle/proof"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	oracletypes "github.com/bandprotocol/chain/v3/x/oracle/types"
)

// proofStores are the stores that MultiStoreProof is built for, in the order of the Merkle tree leaves.
// Adding, removing or renaming a store can change the proof of the oracle store. In that case, the proof
// message, its ABI, and the bridge contracts that verify it must be updated together.
var proofStores = []string{
	"acc", "authz", "bandtss", "bank", "capability", "consensus", "crisis", "distribution",
	"evidence", "feeds", "feegrant", "feeibc", "globalfee", "gov", "ibc", "icahost",
	"liquid", "mint", "oracle", "params", "restake", "rollingseed", "slashing", "staking",
	"transfer", "tss", "tunnel", "upgrade",
}

func innerHash(left, right []byte) []byte {
	return tmhash.Sum(append([]byte{1}, append(append([]byte{}, left...), right...)...))
}

// TestGetMultiStoreProof ensures that the app hash of the real app can be computed from MultiStoreProof
// in the same way as the bridge contracts.
func TestGetMultiStoreProof(t *testing.T) {
	app := bandtesting.SetupWithCustomHome(false, testutil.GetTempDir(t))
	// proofs are only available from height 2
	for range 2 {
		_, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: app.LastBlockHeight() + 1})
		require.NoError(t, err)
		_, err = app.Commit()
		require.NoError(t, err)
	}

	stores := make([]string, 0)
	for name := range app.GetKVStoreKey() {
		stores = append(stores, name)
	}
	sort.Strings(stores)
	require.Equal(t, proofStores, stores)

	res, err := app.Query(t.Context(), &abci.RequestQuery{
		Path:   "/store/oracle/key",
		Data:   oracletypes.RequestCountStoreKey,
		Height: app.LastBlockHeight(),
		Prove:  true,
	})
	require.NoError(t, err)
	require.True(t, res.IsOK(), res.Log)
	require.Len(t, res.ProofOps.Ops, 2)
	require.Equal(t, storetypes.ProofOpSimpleMerkleCommitment, res.ProofOps.Ops[1].Type)

	commitmentProof := &ics23.CommitmentProof{}
	require.NoError(t, commitmentProof.Unmarshal(res.ProofOps.Ops[1].Data))
	ep := commitmentProof.GetExist()
	require.NotNil(t, ep)
	require.Len(t, ep.Path, 5)

	m := proof.GetMultiStoreProof(ep)

	// leaf prefix, key length, key, and size of the value hash
	oracleLeaf := append([]byte{0, 6}, []byte("oracle")...)
	oracleLeaf = append(oracleLeaf, 32)
	oracleLeaf = append(oracleLeaf, tmhash.Sum(m.OracleIAVLStateHash)...)

	appHash := innerHash(
		m.AuthToIcahostStoresMerkleHash,
		innerHash(
			innerHash(
				innerHash(
					m.LiquidToMintStoresMerkleHash,
					innerHash(tmhash.Sum(oracleLeaf), m.ParamsStoreMerkleHash),
				),
				m.RestakeToStakingStoresMerkleHash,
			),
			m.TransferToUpgradeStoresMerkleHash,
		),
	)

	require.Equal(t, app.LastCommitID().Hash, appHash)
}
