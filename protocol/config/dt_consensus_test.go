package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/algorand/go-algorand-sdk/v2/protocol"
)

func TestFnet6(t *testing.T) {
	want := Consensus[protocol.ConsensusV43]
	want.ApprovedUpgrades = map[protocol.ConsensusVersion]uint64{}
	want.LogicSigVersion = 14
	want.EnableSigSchemeFalcon512 = true
	want.EnableSigSchemeEd25519 = true
	want.RequireLogicSigArgAccess = true
	want.AllowGroupedHeartbeats = true
	want.DisallowFeeSinkSender = true
	want.Payouts.SuspendIneligible = true
	want.EnableSigSchemeLogicSig = true
	want.DiscardFailedInnerClearStateDelta = true
	want.EnableSigSchemeMLDSA44 = true
	want.EnableSigSchemeMLDSA65 = true
	want.EnableSigSchemeMLDSA87 = true
	want.EnableSigSchemeSecp256k1 = true
	want.EnableSigSchemeSecp256r1 = true
	want.SigCostVersion = 1
	want.PerSigOpBudgetSurcharge = 50

	require.Equal(t, protocol.ConsensusVersion("fnet6"), protocol.ConsensusVFnet6)
	require.Equal(t, want, Consensus[protocol.ConsensusVFnet6])
	require.Equal(t, map[protocol.ConsensusVersion]uint64{protocol.ConsensusVFnet6: 10000},
		Consensus[protocol.ConsensusVFnet5].ApprovedUpgrades)
}

func TestMaxAbsoluteLogicSigArgsSize(t *testing.T) {
	for version, want := range map[protocol.ConsensusVersion]uint64{
		protocol.ConsensusV17:    0,
		protocol.ConsensusV18:    1000,
		protocol.ConsensusV39:    1000,
		protocol.ConsensusV40:    16000,
		protocol.ConsensusV43:    16000,
		protocol.ConsensusVFnet6: 16000,
	} {
		require.Equal(t, want, Consensus[version].MaxAbsoluteLogicSigArgsSize, version)
	}
}

func TestPreloadRejectsUnknownSigCostVersion(t *testing.T) {
	dir := t.TempDir()
	write := func(sigCostVersion string) {
		body := `{"fnet6":{"SigCostVersion":` + sigCostVersion + `,"ApprovedUpgrades":{}}}`
		require.NoError(t, os.WriteFile(filepath.Join(dir, ConfigurableConsensusProtocolsFilename), []byte(body), 0600))
	}

	write("1")
	_, err := PreloadConfigurableConsensusProtocols(dir)
	require.NoError(t, err)

	write("2")
	_, err = PreloadConfigurableConsensusProtocols(dir)
	require.EqualError(t, err, "protocol fnet6: unsupported SigCostVersion 2")
}

func TestMainlineNeverUpgradesToFnet(t *testing.T) {
	for _, version := range []protocol.ConsensusVersion{
		protocol.ConsensusV41, protocol.ConsensusV42, protocol.ConsensusV43,
	} {
		for next := range Consensus[version].ApprovedUpgrades {
			require.NotContains(t, string(next), "fnet", version)
		}
	}
}
