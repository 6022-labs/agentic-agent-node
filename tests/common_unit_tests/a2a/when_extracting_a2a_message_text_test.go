package a2a_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/stretchr/testify/assert"
)

func TestWhenExtractingA2AMessageText(t *testing.T) {
	t.Parallel()

	t.Run("Given multiple text parts", func(t *testing.T) {
		t.Parallel()

		t.Run("Should concatenate them in order", func(t *testing.T) {
			t.Parallel()

			message := a2a.Message{Parts: []a2a.Part{
				{Text: "foo"},
				{Text: "bar"},
			}}

			assert.Equal(t, "foobar", message.Text())
		})
	})

	t.Run("Given parts without text (non-text variants)", func(t *testing.T) {
		t.Parallel()

		t.Run("Should ignore them and keep only text", func(t *testing.T) {
			t.Parallel()

			message := a2a.Message{Parts: []a2a.Part{
				{Text: "keep"},
				{Text: ""},
			}}

			assert.Equal(t, "keep", message.Text())
		})
	})
}
