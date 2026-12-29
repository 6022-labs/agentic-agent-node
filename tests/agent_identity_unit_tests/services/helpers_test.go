package services_test

import (
	"context"

	runtime_common_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"go.uber.org/mock/gomock"
)

type unitOfWorkKey struct{}

// inUnitOfWork matches the context of a scope opened by a mock unit of work.
var inUnitOfWork = gomock.Cond(func(ctx context.Context) bool { return ctx.Value(unitOfWorkKey{}) != nil })

// newMockUnitOfWork leaves committing to the case.
func newMockUnitOfWork(mockController *gomock.Controller) *runtime_common_mocks.MockUnitOfWorkInterface {
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	mockUnitOfWork.EXPECT().Context().
		Return(context.WithValue(context.Background(), unitOfWorkKey{}, true)).AnyTimes()
	mockUnitOfWork.EXPECT().Rollback().Return(nil).AnyTimes()
	return mockUnitOfWork
}

// newMockUnitOfWorkFactory opens scopes that always commit.
func newMockUnitOfWorkFactory(mockController *gomock.Controller) *runtime_common_mocks.MockUnitOfWorkFactoryInterface {
	mockUnitOfWork := newMockUnitOfWork(mockController)
	mockUnitOfWork.EXPECT().Commit().Return(nil).AnyTimes()
	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(mockUnitOfWork, nil).AnyTimes()
	return mockUnitOfWorkFactory
}
