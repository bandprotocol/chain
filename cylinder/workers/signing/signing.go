package signing

import (
	"bytes"
	"fmt"
	"sync/atomic"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	tmtypes "github.com/cometbft/cometbft/types"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/bandprotocol/chain/v3/cylinder"
	"github.com/bandprotocol/chain/v3/cylinder/client"
	"github.com/bandprotocol/chain/v3/cylinder/context"
	"github.com/bandprotocol/chain/v3/cylinder/metrics"
	"github.com/bandprotocol/chain/v3/cylinder/msg"
	"github.com/bandprotocol/chain/v3/cylinder/parser"
	"github.com/bandprotocol/chain/v3/pkg/logger"
	"github.com/bandprotocol/chain/v3/pkg/tss"
	"github.com/bandprotocol/chain/v3/x/tss/types"
)

// Signing is a worker responsible for the signing process of the tss module.
type Signing struct {
	context *context.Context
	logger  *logger.Logger
	client  *client.Client
	eventCh <-chan ctypes.ResultEvent
	reqID   uint64
}

var _ cylinder.Worker = &Signing{}

// New creates a new instance of the Signing worker.
// It initializes the necessary components and returns the created Signing instance or an error if initialization fails.
func New(ctx *context.Context) (*Signing, error) {
	cli, err := client.New(ctx)
	if err != nil {
		return nil, err
	}

	return &Signing{
		context: ctx,
		logger:  ctx.Logger.With("worker", "Signing"),
		client:  cli,
	}, nil
}

// subscribe subscribes to the request_sign events and initializes the event channel for receiving events.
// It returns an error if the subscription fails.
func (s *Signing) subscribe() (err error) {
	subscriptionQuery := fmt.Sprintf(
		"%s.%s = '%s'",
		types.EventTypeRequestSignature,
		types.AttributeKeyAddress,
		s.context.Config.Granter,
	)
	s.eventCh, err = s.client.Subscribe("Signing", subscriptionQuery, 1000)
	return
}

// handleABCIEvents signs the specific signingID if the given events contain a request_signature event.
func (s *Signing) handleABCIEvents(abciEvents []abci.Event) {
	events := sdk.StringifyEvents(abciEvents)
	for _, ev := range events {
		if ev.Type == types.EventTypeRequestSignature {
			events, err := parser.ParseRequestSignatureEvents(sdk.StringEvents{ev})
			if err != nil {
				s.logger.Error(":cold_sweat: Failed to parse event with error: %s", err)
				return
			}

			for _, event := range events {
				go s.handleSigning(event.SigningID)
			}
		}
	}
}

// handleSigning processes an incoming signing request.
func (s *Signing) handleSigning(sid tss.SigningID) {
	since := time.Now()

	logger := s.logger.With("sid", sid)

	// Query signing detail
	signingRes, err := s.client.QuerySigning(sid)
	if err != nil {
		logger.Error(":cold_sweat: Failed to query signing information: %s", err)

		// set signing failure count for group id 0 if signing request is not found
		gid := uint64(0)
		metrics.IncProcessSigningFailureCount(gid)
		metrics.IncIncomingSigningCount(gid)
		return
	}

	signing := signingRes.SigningResult.Signing
	assignedMember, err := signingRes.GetAssignedMember(s.context.Config.Granter)
	if err != nil {
		return
	}

	// Log
	logger.Info(":delivery_truck: Processing incoming signing request")

	// Set group data
	group, err := s.context.Store.GetGroup(signing.GroupPubKey)
	if err != nil {
		logger.Error(":cold_sweat: Failed to find group in store: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		metrics.IncIncomingSigningCount(uint64(signing.GroupID))
		return
	}
	metrics.IncIncomingSigningCount(uint64(signing.GroupID))

	// Verify binding factor and group public nonce locally before consuming the DE
	if err := verifySigningCommitment(signing, signingRes.SigningResult.CurrentSigningAttempt, assignedMember); err != nil {
		logger.Error(":cold_sweat: Invalid signing commitment: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		return
	}

	// Atomically consume private keys of DE so each nonce pair is used at most once
	privDE, err := s.context.Store.ConsumeDE(types.DE{
		PubD: assignedMember.PubD,
		PubE: assignedMember.PubE,
	})
	if err != nil {
		logger.Error(":cold_sweat: Failed to consume private DE from store: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		return
	}
	metrics.DecOffChainDELeftGauge()

	// Compute own private nonce
	privNonce, err := tss.ComputeOwnPrivNonce(privDE.PrivD, privDE.PrivE, assignedMember.BindingFactor)
	if err != nil {
		logger.Error(":cold_sweat: Failed to compute own private nonce: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		return
	}

	// Compute lagrange
	lagrange, err := tss.ComputeLagrangeCoefficient(group.MemberID, signingRes.GetMemberIDs())
	if err != nil {
		logger.Error(":cold_sweat: Failed to compute lagrange coefficient: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		return
	}

	// Sign the signing
	sig, err := tss.SignSigning(
		signing.GroupPubNonce,
		signing.GroupPubKey,
		signing.Message,
		lagrange,
		privNonce,
		group.PrivKey,
	)
	if err != nil {
		logger.Error(":cold_sweat: Failed to sign signing: %s", err)

		metrics.IncProcessSigningFailureCount(uint64(signing.GroupID))
		return
	}

	// Send MsgSigning
	// handleSigning runs in one goroutine per signing, so reqID must be updated atomically.
	reqID := atomic.AddUint64(&s.reqID, 1)
	s.context.MsgRequestCh <- msg.NewRequest(
		msg.RequestTypeSubmitSignature,
		reqID,
		types.NewMsgSubmitSignature(sid, group.MemberID, sig, s.context.Config.Granter),
		3,
	)

	metrics.ObserveProcessSigningTime(uint64(signing.GroupID), time.Since(since).Seconds())
	metrics.IncProcessSigningSuccessCount(uint64(signing.GroupID))
}

// handlePendingSignings processes the pending signing requests.
func (s *Signing) handlePendingSignings() {
	res, err := s.client.QueryPendingSignings(s.context.Config.Granter)
	if err != nil {
		s.logger.Error(":cold_sweat: Failed to get pending signings: %s", err)
		return
	}

	for _, sid := range res.PendingSignings {
		go s.handleSigning(sid)
	}
}

// Start starts the Signing worker.
// It subscribes to events and starts processing incoming events.
func (s *Signing) Start() {
	s.logger.Info("start")

	err := s.subscribe()
	if err != nil {
		s.context.ErrCh <- err
		return
	}

	s.handlePendingSignings()

	for ev := range s.eventCh {
		switch data := ev.Data.(type) {
		case tmtypes.EventDataTx:
			go s.handleABCIEvents(data.Result.Events)
		case tmtypes.EventDataNewBlock:
			go s.handleABCIEvents(data.ResultFinalizeBlock.Events)
		}
	}
}

// Stop stops the Signing worker.
func (s *Signing) Stop() error {
	s.logger.Info("stop")
	return s.client.Stop()
}

// GetResponseReceivers returns the message response receivers of the worker.
func (s *Signing) GetResponseReceivers() []*msg.ResponseReceiver {
	return nil
}

// verifySigningCommitment recomputes the commitment, own binding factor, and group public nonce
// from the assigned members and verifies they match the queried signing parameters.
func verifySigningCommitment(
	signing types.Signing,
	attempt *types.SigningAttempt,
	ownMember types.AssignedMember,
) error {
	if attempt == nil {
		return fmt.Errorf("signing %d has no current attempt", signing.ID)
	}

	assignedMembers := types.AssignedMembers(attempt.AssignedMembers)
	commitment, err := tss.ComputeCommitment(
		assignedMembers.MemberIDs(),
		assignedMembers.PubDs(),
		assignedMembers.PubEs(),
	)
	if err != nil {
		return fmt.Errorf("failed to compute commitment: %w", err)
	}

	pubNonces := make([]tss.Point, 0, len(assignedMembers))
	for _, am := range assignedMembers {
		bf, err := tss.ComputeOwnBindingFactor(am.MemberID, signing.Message, commitment)
		if err != nil {
			return fmt.Errorf("failed to compute binding factor for member %d: %w", am.MemberID, err)
		}
		if am.MemberID == ownMember.MemberID && !bytes.Equal(bf, ownMember.BindingFactor) {
			return fmt.Errorf("binding factor mismatch for member %d", am.MemberID)
		}

		pubNonce, err := tss.ComputeOwnPubNonce(am.PubD, am.PubE, bf)
		if err != nil {
			return fmt.Errorf("failed to compute public nonce for member %d: %w", am.MemberID, err)
		}
		pubNonces = append(pubNonces, pubNonce)
	}

	groupPubNonce, err := tss.SumPoints(pubNonces...)
	if err != nil {
		return fmt.Errorf("failed to sum public nonces: %w", err)
	}
	if !bytes.Equal(groupPubNonce, signing.GroupPubNonce) {
		return fmt.Errorf("group public nonce mismatch for signing %d", signing.ID)
	}

	return nil
}
