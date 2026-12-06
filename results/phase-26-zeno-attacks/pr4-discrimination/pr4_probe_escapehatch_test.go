package tests

// Discrimination probe for digitalSloth/go-zenon#4: the escape-hatch time
// challenge is namespaced per domain at head (scope methodName/domainId);
// at base a8183083 all domains share one challenge record, so initiating
// domain 2 clobbers domain 1's pending challenge and the completion below
// finds no record. Copied verbatim from the head test
// TestSettlement_InitiateEscapeHatch_Stub.

import (
	"testing"

	g "github.com/zenon-network/go-zenon/chain/genesis/mock"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/rpc/api"
	"github.com/zenon-network/go-zenon/vm/constants"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
	"github.com/zenon-network/go-zenon/zenon/mock"
)

func TestPR4ProbeEscapeHatchPerDomain(t *testing.T) {
	z := mock.NewMockZenon(t)
	defer z.StopPanic()
	activateOffchainExecution(t, z)
	defer z.SaveLogs(common.EmbeddedLogger).Equals(t, ``)
	saveBridgeConstants(t)
	constants.MinAdministratorDelay = 20

	savedAdmin := types.NetworkAdmin
	types.NetworkAdmin = g.User5.Address
	defer func() { types.NetworkAdmin = savedAdmin }()

	domainId := uint32(1)
	otherDomain := uint32(2)
	registerDomains(t, z, domainId, otherDomain)

	call := z.CallContract(initiateEscapeHatchStep(g.User5.Address, domainId))
	z.InsertNewMomentum()
	z.InsertNewMomentum()
	call.Error(t, nil)

	_, context, err := api.GetFrontierContext(z.Chain(), types.SettlementContract)
	common.FailIfErr(t, err)
	if _, err := definition.GetEscapeHatchRecord(context.Storage(), domainId); err != constants.ErrDataNonExistent {
		t.Fatalf("expected no record before challenge completes, got err %v", err)
	}

	frMom, err := z.Chain().GetFrontierMomentumStore().GetFrontierMomentum()
	common.FailIfErr(t, err)
	z.InsertMomentumsTo(frMom.Height + constants.MinAdministratorDelay)

	settlementCall(t, z, initiateEscapeHatchStep(g.User5.Address, otherDomain), nil)
	call = z.CallContract(initiateEscapeHatchStep(g.User5.Address, domainId))
	z.InsertNewMomentum()
	z.InsertNewMomentum()
	call.Error(t, nil)

	_, context, err = api.GetFrontierContext(z.Chain(), types.SettlementContract)
	common.FailIfErr(t, err)
	record, err := definition.GetEscapeHatchRecord(context.Storage(), domainId)
	common.FailIfErr(t, err)
	if record.DomainId != domainId {
		t.Fatalf("expected domainId %d, got %d", domainId, record.DomainId)
	}
	completionMom, err := z.Chain().GetFrontierMomentumStore().GetFrontierMomentum()
	common.FailIfErr(t, err)
	if record.TriggeredAtHeight > completionMom.Height {
		t.Fatalf("expected triggeredAtHeight <= frontier height, got %d > %d", record.TriggeredAtHeight, completionMom.Height)
	}
	if _, err := definition.GetEscapeHatchRecord(context.Storage(), otherDomain); err != constants.ErrDataNonExistent {
		t.Fatalf("expected the second domain to still be in its challenge period, got %v", err)
	}
	advanceMomentums(t, z, constants.MinAdministratorDelay)
	settlementCall(t, z, initiateEscapeHatchStep(g.User5.Address, otherDomain), nil)
	otherRecord, err := definition.GetEscapeHatchRecord(settlementStorage(t, z), otherDomain)
	common.FailIfErr(t, err)
	if otherRecord.DomainId != otherDomain {
		t.Fatalf("expected domainId %d, got %d", otherDomain, otherRecord.DomainId)
	}
}
