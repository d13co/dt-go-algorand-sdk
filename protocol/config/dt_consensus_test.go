package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/algorand/go-algorand-sdk/v2/protocol"
)

// setFnet6Params sets what fnet6 has on top of v43, besides its TEAL version.
func setFnet6Params(p *ConsensusParams) {
	p.EnableSigSchemeFalcon512 = true
	p.EnableSigSchemeEd25519 = true
	p.RequireLogicSigArgAccess = true
	p.AllowGroupedHeartbeats = true
	p.DisallowFeeSinkSender = true
	p.Payouts.SuspendIneligible = true
	p.EnableSigSchemeLogicSig = true
	p.DiscardFailedInnerClearStateDelta = true
	p.EnableSigSchemeMLDSA44 = true
	p.EnableSigSchemeMLDSA65 = true
	p.EnableSigSchemeMLDSA87 = true
	p.EnableSigSchemeSecp256k1 = true
	p.EnableSigSchemeSecp256r1 = true
	p.SigCostVersion = 1
	p.PerSigOpBudgetSurcharge = 50
}

func TestFnet6(t *testing.T) {
	want := Consensus[protocol.ConsensusV43]
	want.ApprovedUpgrades = map[protocol.ConsensusVersion]uint64{}
	want.LogicSigVersion = 14
	setFnet6Params(&want)

	require.Equal(t, protocol.ConsensusVersion("fnet6"), protocol.ConsensusVFnet6)
	require.Equal(t, want, Consensus[protocol.ConsensusVFnet6])
	require.Equal(t, map[protocol.ConsensusVersion]uint64{protocol.ConsensusVFnet6: 10000},
		Consensus[protocol.ConsensusVFnet5].ApprovedUpgrades)
}

// vFuture can add to what fnet6 previews, which is all in it already.
func TestFutureHasFnet6Params(t *testing.T) {
	want := Consensus[protocol.ConsensusFuture]
	setFnet6Params(&want)
	require.Equal(t, want, Consensus[protocol.ConsensusFuture])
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

func TestConsensusFileWithUnknownSigCostVersion(t *testing.T) {
	dir := t.TempDir()
	write := func(sigCostVersion string) {
		body := `{"custom":{"SigCostVersion":` + sigCostVersion + `,"ApprovedUpgrades":{}}}`
		require.NoError(t, os.WriteFile(filepath.Join(dir, ConfigurableConsensusProtocolsFilename), []byte(body), 0600))
	}

	write("1")
	merged, err := PreloadConfigurableConsensusProtocols(dir)
	require.NoError(t, err)
	require.Contains(t, merged, protocol.ConsensusVersion("custom"))

	write("2")
	_, err = PreloadConfigurableConsensusProtocols(dir)
	require.EqualError(t, err, "protocol custom: unsupported SigCostVersion 2")
	before := Consensus.DeepCopy()
	require.EqualError(t, LoadConfigurableConsensusProtocols(dir), "protocol custom: unsupported SigCostVersion 2")
	require.Equal(t, before, Consensus)
}

func TestOnlyFnetUpgradesToFnet(t *testing.T) {
	for version, params := range Consensus {
		if strings.HasPrefix(string(version), "fnet") {
			continue
		}
		for next := range params.ApprovedUpgrades {
			require.False(t, strings.HasPrefix(string(next), "fnet"), "%s upgrades to %s", version, next)
		}
	}
}
