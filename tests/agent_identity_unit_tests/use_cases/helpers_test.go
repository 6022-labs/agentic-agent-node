package use_cases_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/textproto"
	"testing"

	runtime_common_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// newMultipartFileHeader builds a *multipart.FileHeader from raw bytes for the save use case.
func newMultipartFileHeader(t *testing.T, content []byte, contentType string) *multipart.FileHeader {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="image"; filename="base.png"`)
	h.Set("Content-Type", contentType)
	part, err := writer.CreatePart(h)
	assert.NoError(t, err)
	_, err = part.Write(content)
	assert.NoError(t, err)
	assert.NoError(t, writer.Close())

	form, err := multipart.NewReader(body, writer.Boundary()).ReadForm(1 << 20)
	assert.NoError(t, err)
	return form.File["image"][0]
}

type unitOfWorkContextKey struct{}

// newMockUnitOfWork carries a context distinct from the caller's, so a case can tell writes inside the scope apart.
func newMockUnitOfWork(
	mockController *gomock.Controller,
) (*runtime_common_mocks.MockUnitOfWorkInterface, context.Context) {
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkContextKey{}, "unit_of_work")
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()
	mockUnitOfWork.EXPECT().Rollback().Return(nil).AnyTimes()
	return mockUnitOfWork, unitOfWorkCtx
}
