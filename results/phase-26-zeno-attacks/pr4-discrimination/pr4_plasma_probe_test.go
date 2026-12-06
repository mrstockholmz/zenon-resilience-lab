package vm

// Discrimination probe for digitalSloth/go-zenon#4 (head 2801f272): a send
// to the Settlement contract with Data above MaxDataLength must be rejected
// with ErrABDataTooBig even when the selector is a known Settlement method
// (here RelayMessage with an oversized proof). At base a8183083 the same
// block is priced (dataPlasma) instead of rejected.

import (
	"testing"

	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/verifier"
	"github.com/zenon-network/go-zenon/vm/constants"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
	"github.com/zenon-network/go-zenon/vm/vm_context"
)

type pr4SettlementCtx struct{ vm_context.AccountVmContext }

func (pr4SettlementCtx) IsAcceleratorSporkEnforced() bool        { return false }
func (pr4SettlementCtx) IsBridgeAndLiquiditySporkEnforced() bool { return false }
func (pr4SettlementCtx) IsHtlcSporkEnforced() bool               { return false }
func (pr4SettlementCtx) IsDynamicPlasmaSporkEnforced() bool      { return false }
func (pr4SettlementCtx) IsPtlcSporkEnforced() bool               { return false }
func (pr4SettlementCtx) IsOffchainExecutionSporkEnforced() bool  { return true }

func TestPR4ProbeSettlementOversizeData(t *testing.T) {
	// A valid RelayMessage ABI payload whose proof pushes Data past the cap.
	proof := make([]byte, constants.MaxDataLength)
	data, err := definition.ABISettlement.PackMethod(
		definition.SettlementRelayMessageMethodName, uint32(1), uint64(0), make([]byte, 132), proof)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= constants.MaxDataLength {
		t.Fatalf("probe construction: data %d bytes, want > %d", len(data), constants.MaxDataLength)
	}
	block := &nom.AccountBlock{ToAddress: types.SettlementContract, Data: data}
	if _, err := GetBasePlasmaForAccountBlock(pr4SettlementCtx{}, block); err != verifier.ErrABDataTooBig {
		t.Fatalf("oversized settlement send: got %v, want %v", err, verifier.ErrABDataTooBig)
	}
}
