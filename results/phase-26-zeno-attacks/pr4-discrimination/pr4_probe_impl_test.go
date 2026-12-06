package implementation

// Discrimination probes for digitalSloth/go-zenon#4 (head 2801f272).
// Each probe asserts the HEAD behavior; against the base a8183083 the same
// probe must FAIL (the base accepts/blocks differently). Self-contained:
// only helpers that exist identically in both trees are used.

import (
	"math/big"
	"testing"

	"github.com/zenon-network/go-zenon/chain/nom"
	"github.com/zenon-network/go-zenon/common"
	"github.com/zenon-network/go-zenon/common/types"
	"github.com/zenon-network/go-zenon/vm/constants"
	"github.com/zenon-network/go-zenon/vm/embedded/definition"
)

// Probe 1: a contract withdrawal whose input index lies outside the batch's
// [FirstInputSeq, LastInputSeq] range must be rejected.
func TestPR4ProbeWithdrawalInputRange(t *testing.T) {
	storage := feeTestStorage()
	msg := contractMsg(1<<40, 7, relayRecipientA, 1)
	elements := encodeAll(msg)
	tree := buildTestTree(elements)
	batch := &definition.BatchEntry{
		BatchEntryKey:    definition.BatchEntryKey{DomainId: relayDomain, BatchId: relayBatch},
		FirstInputSeq:    5,
		LastInputSeq:     8,
		OutboxRoot:       tree.root(),
		FinalizeAtHeight: relayFinalizeAt,
		AssetFlowSummary: flowSummary(flowEntry(znnAssetId(), 0, 100)),
	}
	common.FailIfErr(t, batch.Save(storage))
	common.FailIfErr(t, (&definition.AssetConfig{DomainId: relayDomain, AssetId: znnAssetId(), MaxBatchWithdrawal: big.NewInt(100)}).Save(storage))
	seedCounters(t, storage, relayDomain, znnAssetId(), 500, 0, 0)

	err := registerWithdrawal(storage, relayFinalizeAt, relayDomain, relayBatch, elements[0], tree.proof(0))
	// the sentinel constant is new in this PR; compare by message so the
	// probe also compiles against the base tree
	if err == nil || err.Error() != "settlement withdrawal input index is outside the batch" {
		t.Fatalf("out-of-range input index: got %v, want ErrSettlementWithdrawalInputRange", err)
	}
}

// Probe 2: a contract withdrawal that fits the configured cap but exceeds the
// batch's committed withdrawal debit must be rejected.
func TestPR4ProbeContractDebitBound(t *testing.T) {
	storage := feeTestStorage()
	msg := contractMsg(5, 0, relayRecipientA, 50)
	elements := encodeAll(msg)
	tree := buildTestTree(elements)
	batch := &definition.BatchEntry{
		BatchEntryKey:    definition.BatchEntryKey{DomainId: relayDomain, BatchId: relayBatch},
		FirstInputSeq:    5,
		LastInputSeq:     5,
		OutboxRoot:       tree.root(),
		FinalizeAtHeight: relayFinalizeAt,
		AssetFlowSummary: flowSummary(flowEntry(znnAssetId(), 0, 30)), // committed debit 30
	}
	common.FailIfErr(t, batch.Save(storage))
	common.FailIfErr(t, (&definition.AssetConfig{DomainId: relayDomain, AssetId: znnAssetId(), MaxBatchWithdrawal: big.NewInt(100)}).Save(storage))
	seedCounters(t, storage, relayDomain, znnAssetId(), 500, 0, 0)

	err := registerWithdrawal(storage, relayFinalizeAt, relayDomain, relayBatch, elements[0], tree.proof(0))
	if err != constants.ErrSettlementWithdrawalCapExceeded {
		t.Fatalf("withdrawal above committed debit: got %v, want %v", err, constants.ErrSettlementWithdrawalCapExceeded)
	}
}

// Probe 3: a domain-scoped relay pause must NOT block the shared fee pool;
// only a global relay pause does.
func TestPR4ProbeFeeEpochDomainPause(t *testing.T) {
	storage := feeTestStorage()
	seedPending(t, storage, 0, "pillar-a", 101)
	seedEpoch(t, storage, 0, 0)
	seedCollected(t, storage, 101)
	common.FailIfErr(t, (&definition.PauseState{RelayPaused: true}).SaveDomain(storage, 6))

	burn, err := settleNextFeeEpoch(storage, feeEpochLen, feeTestPillars())
	common.FailIfErr(t, err)
	expectBig(t, "burn with domain relay pause", burn, 30)
}

// Probe 4: a global pause must carry domain id 0.
func TestPR4ProbePauseGlobalWithDomain(t *testing.T) {
	method := &SettlementPauseMethod{MethodName: definition.SettlementPauseMethodName}
	data, err := definition.ABISettlement.PackMethod(method.MethodName, uint32(1), true, definition.PauseScopeSubmit, true)
	common.FailIfErr(t, err)
	block := &nom.AccountBlock{Amount: big.NewInt(0), Data: data}
	if err := method.ValidateSendBlock(block); err != constants.ErrForbiddenParam {
		t.Fatalf("global pause with domain id: got %v, want %v", err, constants.ErrForbiddenParam)
	}
}

// Probe 5: an inclusion proof above 4+MaxMerkleProofDepth*33 bytes must be
// rejected at send validation.
func TestPR4ProbeRelayProofBound(t *testing.T) {
	method := &SettlementRelayMessageMethod{MethodName: definition.SettlementRelayMessageMethodName}
	msg := contractMsg(5, 0, relayRecipientA, 1)
	message := encodeAll(msg)[0]
	maxProofBytes := 4 + constants.MaxMerkleProofDepth*33
	pack := func(proof []byte) *nom.AccountBlock {
		data, err := definition.ABISettlement.PackMethod(method.MethodName, relayDomain, relayBatch, message, proof)
		common.FailIfErr(t, err)
		return &nom.AccountBlock{Address: relayRecipientA, Amount: big.NewInt(0), Data: data}
	}
	common.FailIfErr(t, method.ValidateSendBlock(pack(make([]byte, maxProofBytes))))
	expectErr(t, "proof above the bound", method.ValidateSendBlock(pack(make([]byte, maxProofBytes+1))), constants.ErrForbiddenParam)
}

// Probe 6 (control): an in-range withdrawal within the committed debit is
// still accepted at head — the new checks do not break the honest path.
func TestPR4ProbeHonestWithdrawalAccepted(t *testing.T) {
	storage := feeTestStorage()
	msg := contractMsg(6, 0, relayRecipientA, 25)
	elements := encodeAll(msg)
	tree := buildTestTree(elements)
	batch := &definition.BatchEntry{
		BatchEntryKey:    definition.BatchEntryKey{DomainId: relayDomain, BatchId: relayBatch},
		FirstInputSeq:    5,
		LastInputSeq:     8,
		OutboxRoot:       tree.root(),
		FinalizeAtHeight: relayFinalizeAt,
		AssetFlowSummary: flowSummary(flowEntry(znnAssetId(), 0, 30)),
	}
	common.FailIfErr(t, batch.Save(storage))
	common.FailIfErr(t, (&definition.AssetConfig{DomainId: relayDomain, AssetId: znnAssetId(), MaxBatchWithdrawal: big.NewInt(100)}).Save(storage))
	seedCounters(t, storage, relayDomain, znnAssetId(), 500, 0, 0)

	common.FailIfErr(t, registerWithdrawal(storage, relayFinalizeAt, relayDomain, relayBatch, elements[0], tree.proof(0)))
	total, err := definition.GetBatchWithdrawalTotal(storage, relayDomain, relayBatch, znnAssetId())
	common.FailIfErr(t, err)
	expectBig(t, "contract total", total.ContractAmount, 25)
}

var _ = types.ZeroHash // keep types import used in both trees
