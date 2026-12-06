package services

import (
	"context"
	"sync"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/settings"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ConversationTurnGuard leases the conversation row for one turn, across replicas.
type ConversationTurnGuard struct {
	logger                 *zap.Logger
	conversationRepository repositories.ConversationRepositoryInterface
	conversationSettings   *settings.ConversationSettings
}

func NewConversationTurnGuard(
	logger *zap.Logger,
	conversationRepository repositories.ConversationRepositoryInterface,
	conversationSettings *settings.ConversationSettings,
) *ConversationTurnGuard {
	return &ConversationTurnGuard{
		logger:                 logger,
		conversationRepository: conversationRepository,
		conversationSettings:   conversationSettings,
	}
}

func (g *ConversationTurnGuard) Acquire(ctx context.Context, conversationId string) (func(), error) {
	leaseId := uuid.NewString()
	claimed, err := g.conversationRepository.ClaimLease(
		ctx,
		conversationId,
		leaseId,
		g.conversationSettings.LeaseDuration,
	)
	if err != nil {
		// The claim may have committed before failing.
		g.releaseLease(context.WithoutCancel(ctx), conversationId, leaseId)
		return nil, err
	}
	if !claimed {
		return nil, apperrors.ErrConversationBusy
	}

	// A hang-up must not cut the lease short or skip its release.
	leaseCtx := context.WithoutCancel(ctx)
	renewCtx, cancelRenew := context.WithCancel(leaseCtx)
	stop := make(chan struct{})
	renewed := make(chan struct{})
	go g.renew(renewCtx, conversationId, leaseId, stop, renewed)

	var once sync.Once
	return func() {
		once.Do(func() {
			close(stop)
			cancelRenew()
			<-renewed
			g.releaseLease(leaseCtx, conversationId, leaseId)
		})
	}, nil
}

func (g *ConversationTurnGuard) renew(
	ctx context.Context,
	conversationId string,
	leaseId string,
	stop <-chan struct{},
	renewed chan<- struct{},
) {
	defer close(renewed)
	interval := g.renewal()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			claimed, err := g.renewOnce(ctx, conversationId, leaseId, interval)
			if err != nil {
				// Release cancelled the renewal: not a failure.
				if ctx.Err() != nil {
					return
				}
				g.logger.Warn("failed to renew conversation lease",
					zap.String("conversation_id", conversationId), zap.Error(err))
				continue
			}
			if !claimed {
				g.logger.Warn("conversation lease lost", zap.String("conversation_id", conversationId))
				return
			}
		}
	}
}

// releaseLease is bounded: a stuck database must not delay the answer.
func (g *ConversationTurnGuard) releaseLease(ctx context.Context, conversationId string, leaseId string) {
	ctx, cancel := context.WithTimeout(ctx, g.renewal())
	defer cancel()
	if err := g.conversationRepository.ReleaseLease(ctx, conversationId, leaseId); err != nil {
		g.logger.Warn("failed to release conversation lease",
			zap.String("conversation_id", conversationId), zap.Error(err))
	}
}

// renewOnce is bounded so a stuck call never blocks release.
func (g *ConversationTurnGuard) renewOnce(
	ctx context.Context,
	conversationId string,
	leaseId string,
	interval time.Duration,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, interval)
	defer cancel()
	return g.conversationRepository.RenewLease(ctx, conversationId, leaseId, g.conversationSettings.LeaseDuration)
}

func (g *ConversationTurnGuard) renewal() time.Duration {
	return g.conversationSettings.LeaseDuration / 3
}
