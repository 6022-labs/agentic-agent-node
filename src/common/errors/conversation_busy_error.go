package errors

import stderrors "errors"

// ErrConversationBusy means another turn is answering the conversation.
var ErrConversationBusy = stderrors.New("conversation busy with another turn")
