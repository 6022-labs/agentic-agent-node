package errors

import stderrors "errors"

// ErrCollectionChainUnreachable means the node has no RPC or collections manager on the collection's chain.
var ErrCollectionChainUnreachable = stderrors.New("node has no RPC or collections manager for this network")
