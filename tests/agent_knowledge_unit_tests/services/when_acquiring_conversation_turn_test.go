package services_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/settings"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	knowledge_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_knowledge_mocks/repositories_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const turnConversationId = "conv-1"

type WhenAcquiringConversationTurnTestingSuite struct {
	sut *services.ConversationTurnGuard

	mockConversationRepository *knowledge_mocks.MockConversationRepositoryInterface
}

// renewalSeconds: 60 keeps renewal out of a test, 1 lets it tick.
func WhenAcquiringConversationTurnBeforeEach(
	t *testing.T,
	renewalSeconds int,
) *WhenAcquiringConversationTurnTestingSuite {
	mockController := gomock.NewController(t)

	mockConversationRepository := knowledge_mocks.NewMockConversationRepositoryInterface(mockController)

	return &WhenAcquiringConversationTurnTestingSuite{
		sut: services.NewConversationTurnGuard(
			zap.NewNop(),
			mockConversationRepository,
			&settings.ConversationSettings{LeaseDuration: time.Duration(3*renewalSeconds) * time.Second},
		),
		mockConversationRepository: mockConversationRepository,
	}
}

func TestWhenAcquiringConversationTurn(t *testing.T) {
	t.Parallel()

	t.Run("Given a free conversation", func(t *testing.T) {
		t.Parallel()

		t.Run("Should claim it for the lease and release that same lease once", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 60)
			var claimedLeaseId string
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), 180*time.Second).
				DoAndReturn(func(_ context.Context, _ string, leaseId string, _ time.Duration) (bool, error) {
					claimedLeaseId = leaseId
					return true, nil
				})
			suite.mockConversationRepository.EXPECT().
				ReleaseLease(gomock.Any(), turnConversationId, gomock.Any()).
				DoAndReturn(func(_ context.Context, _ string, leaseId string) error {
					assert.Equal(t, claimedLeaseId, leaseId)
					return nil
				}).
				Times(1)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)

			assert.NoError(t, err)
			if assert.NotNil(t, release) {
				release()
				release()
			}
		})

		t.Run("Should release it even after the caller's context is canceled", func(t *testing.T) {
			t.Parallel()

			var releaseCtxErr error
			suite := WhenAcquiringConversationTurnBeforeEach(t, 60)
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(true, nil)
			suite.mockConversationRepository.EXPECT().
				ReleaseLease(gomock.Any(), turnConversationId, gomock.Any()).
				DoAndReturn(func(ctx context.Context, _ string, _ string) error {
					releaseCtxErr = ctx.Err()
					return releaseCtxErr
				}).
				Times(1)
			ctx, cancel := context.WithCancel(context.Background())

			release, err := suite.sut.Acquire(ctx, turnConversationId)
			cancel()
			release()

			assert.NoError(t, err)
			assert.NoError(t, releaseCtxErr)
		})
	})

	t.Run("Given a conversation another turn holds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail with ErrConversationBusy", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 60)
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(false, nil)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)

			assert.ErrorIs(t, err, apperrors.ErrConversationBusy)
			assert.Nil(t, release)
		})
	})

	t.Run("Given claiming the conversation fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should free a claim that may have committed and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 60)
			var claimedLeaseId, releasedLeaseId string
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, _ string, leaseId string, _ time.Duration) (bool, error) {
					claimedLeaseId = leaseId
					return false, errors.New("db blew")
				})
			suite.mockConversationRepository.EXPECT().
				ReleaseLease(gomock.Any(), turnConversationId, gomock.Any()).
				DoAndReturn(func(_ context.Context, _ string, leaseId string) error {
					releasedLeaseId = leaseId
					return nil
				})

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)

			assert.ErrorContains(t, err, "db blew")
			assert.Nil(t, release)
			assert.Equal(t, claimedLeaseId, releasedLeaseId)
		})
	})

	t.Run("Given a turn held past its renewal interval", func(t *testing.T) {
		t.Parallel()

		t.Run("Should renew the lease under the lease id it claimed", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 1)
			var claimedLeaseId, renewedLeaseId string
			var renewals atomic.Int32
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), 3*time.Second).
				DoAndReturn(func(_ context.Context, _ string, leaseId string, _ time.Duration) (bool, error) {
					claimedLeaseId = leaseId
					return true, nil
				})
			suite.mockConversationRepository.EXPECT().
				RenewLease(gomock.Any(), turnConversationId, gomock.Any(), 3*time.Second).
				DoAndReturn(func(_ context.Context, _ string, leaseId string, _ time.Duration) (bool, error) {
					if renewals.Add(1) == 1 {
						renewedLeaseId = leaseId
					}
					return true, nil
				}).
				MinTimes(1)
			suite.mockConversationRepository.EXPECT().ReleaseLease(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)
			assert.NoError(t, err)
			assert.Eventually(t, func() bool { return renewals.Load() >= 1 }, 3*time.Second, 50*time.Millisecond)
			release()

			assert.Equal(t, claimedLeaseId, renewedLeaseId)
		})
	})

	t.Run("Given a lease lost to another turn", func(t *testing.T) {
		t.Parallel()

		t.Run("Should stop renewing it", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 1)
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(true, nil)
			suite.mockConversationRepository.EXPECT().
				RenewLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(false, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().ReleaseLease(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)
			assert.NoError(t, err)
			// Two intervals: a second renewal would fail the mock.
			time.Sleep(2500 * time.Millisecond)
			release()
		})
	})

	t.Run("Given a renewal stuck on the database", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel the renewal and release at once", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 1)
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(true, nil)
			renewing := make(chan struct{})
			suite.mockConversationRepository.EXPECT().
				RenewLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				DoAndReturn(func(ctx context.Context, _ string, _ string, _ time.Duration) (bool, error) {
					close(renewing)
					<-ctx.Done()
					return false, ctx.Err()
				})
			suite.mockConversationRepository.EXPECT().
				ReleaseLease(gomock.Any(), turnConversationId, gomock.Any()).
				Return(nil)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)
			assert.NoError(t, err)
			select {
			case <-renewing:
			case <-time.After(3 * time.Second):
				t.Fatal("the lease was never renewed")
			}
			released := make(chan struct{})
			go func() {
				release()
				close(released)
			}()

			select {
			case <-released:
			case <-time.After(500 * time.Millisecond):
				t.Fatal("release waited on the stuck renewal")
			}
		})
	})

	t.Run("Given renewing the lease fails once", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep renewing it", func(t *testing.T) {
			t.Parallel()

			suite := WhenAcquiringConversationTurnBeforeEach(t, 1)
			suite.mockConversationRepository.EXPECT().
				ClaimLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				Return(true, nil)
			var renewals atomic.Int32
			suite.mockConversationRepository.EXPECT().
				RenewLease(gomock.Any(), turnConversationId, gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, string, string, time.Duration) (bool, error) {
					if renewals.Add(1) == 1 {
						return false, errors.New("db blip")
					}
					return true, nil
				}).
				MinTimes(2)
			suite.mockConversationRepository.EXPECT().ReleaseLease(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

			release, err := suite.sut.Acquire(context.Background(), turnConversationId)
			assert.NoError(t, err)
			assert.Eventually(t, func() bool { return renewals.Load() >= 2 }, 4*time.Second, 50*time.Millisecond)
			release()
		})
	})
}
