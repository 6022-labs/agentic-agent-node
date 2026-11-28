package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/abi"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/factory/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/helper"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/samber/lo"
)

// rpcFailureCodes are JSON-RPC codes for node-side faults: internal error, resource unavailable, limit exceeded.
var rpcFailureCodes = []int{-32603, -32002, -32005}

// rpcFailureMessages flag transient node faults that share the generic -32000 code with execution errors.
var rpcFailureMessages = []string{
	"timeout",
	"timed out",
	"header not found",
	"rate limit",
	"too many requests",
	"capacity",
}

// Erc20Validator probes an asset per chain: ERC-20 reads, EIP-3009 support and EIP-712 domain.
type Erc20Validator struct {
	ethClientFactory interfaces.EthClientFactoryInterface
}

func NewErc20Validator(ethClientFactory interfaces.EthClientFactoryInterface) *Erc20Validator {
	return &Erc20Validator{ethClientFactory: ethClientFactory}
}

func (v *Erc20Validator) ValidateErc20(
	ctx context.Context,
	chainId string,
	asset string,
) (enums.AssetTransferMethod, string, string, error) {
	// Numeric id for the EIP-712 domain separator.
	evmChainId, err := strconv.ParseUint(chainId, 10, 64)
	if err != nil {
		return "", "", "", err
	}
	client, err := v.ethClientFactory.For(chainId)
	if err != nil {
		return "", "", "", err
	}
	token, err := abi.NewErc20Caller(common.HexToAddress(asset), client)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to bind ERC-20 at %s: %w", asset, err)
	}

	callOpts := &bind.CallOpts{Context: ctx}
	probes := []struct {
		name string
		call func() error
	}{
		{"decimals()", func() error { _, err := token.Decimals(callOpts); return err }},
		{"symbol()", func() error { _, err := token.Symbol(callOpts); return err }},
		{"totalSupply()", func() error { _, err := token.TotalSupply(callOpts); return err }},
	}
	for _, probe := range probes {
		if err := probe.call(); err != nil {
			if errors.Is(err, bind.ErrNoCode) {
				return "", "", "", fmt.Errorf("no contract deployed at %s on chain %s", asset, chainId)
			}
			if v.isRpcFailure(err) {
				return "", "", "", v.rpcUnavailable(err)
			}
			return "", "", "", fmt.Errorf("no ERC-20 token answers %s at %s on chain %s", probe.name, asset, chainId)
		}
	}

	method, name, version, err := v.detectTransferMethod(token, int64(evmChainId), asset, callOpts)
	if err != nil {
		return "", "", "", v.rpcUnavailable(err)
	}
	return method, name, version, nil
}

func (v *Erc20Validator) rpcUnavailable(cause error) error {
	return apperrors.NewUnavailableError("chain_rpc_unavailable", "the chain RPC failed while probing the token", cause)
}

// detectTransferMethod needs both EIP-3009 and a usable EIP-712 domain for eip3009; any other ERC-20 uses Permit2.
func (v *Erc20Validator) detectTransferMethod(
	token *abi.Erc20Caller,
	chainId int64,
	asset string,
	callOpts *bind.CallOpts,
) (enums.AssetTransferMethod, string, string, error) {
	supported, err := v.supportsEip3009(token, callOpts)
	if err != nil || !supported {
		return enums.AssetTransferMethodPermit2, "", "", err
	}
	name, version, ok, err := v.eip712Domain(token, chainId, asset, callOpts)
	if err != nil {
		return "", "", "", err
	}
	if ok {
		return enums.AssetTransferMethodEip3009, name, version, nil
	}
	return enums.AssetTransferMethodPermit2, "", "", nil
}

// supportsEip3009 reads authorizationState, the EIP-3009 view that EIP-2612-only tokens lack.
func (v *Erc20Validator) supportsEip3009(token *abi.Erc20Caller, callOpts *bind.CallOpts) (bool, error) {
	_, err := token.AuthorizationState(callOpts, common.Address{}, [32]byte{})
	return v.answered(err)
}

// eip712Domain reads eip712Domain(), or else name()/version() checked against DOMAIN_SEPARATOR().
func (v *Erc20Validator) eip712Domain(
	token *abi.Erc20Caller,
	chainId int64,
	asset string,
	callOpts *bind.CallOpts,
) (string, string, bool, error) {
	domain, err := token.Eip712Domain(callOpts)
	if ok, err := v.answered(err); err != nil || ok {
		return domain.Name, domain.Version, ok, err
	}

	name, err := token.Name(callOpts)
	if ok, err := v.answered(err); err != nil || !ok {
		return "", "", false, err
	}
	version, err := token.Version(callOpts)
	if ok, err := v.answered(err); err != nil || !ok {
		return "", "", false, err
	}
	separator, err := token.DOMAINSEPARATOR(callOpts)
	if ok, err := v.answered(err); err != nil || !ok {
		return "", "", false, err
	}
	if helper.ComputeDomainSeparator(name, version, chainId, asset) != separator {
		return "", "", false, nil
	}
	return name, version, true, nil
}

// answered reports whether a view call returned; a revert or undecodable output is a no, an RPC failure an error.
func (v *Erc20Validator) answered(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	if v.isRpcFailure(err) {
		return false, err
	}
	return false, nil
}

// isRpcFailure is true only for known transport and node faults; any other node error is the token answering no.
func (v *Erc20Validator) isRpcFailure(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, rpc.ErrClientQuit) {
		return true
	}
	var httpErr rpc.HTTPError
	var netErr net.Error
	var syntaxErr *json.SyntaxError
	if errors.As(err, &httpErr) || errors.As(err, &netErr) || errors.As(err, &syntaxErr) {
		return true
	}
	var rpcErr rpc.Error
	if !errors.As(err, &rpcErr) {
		return false
	}
	if lo.Contains(rpcFailureCodes, rpcErr.ErrorCode()) {
		return true
	}
	message := strings.ToLower(rpcErr.Error())
	return lo.SomeBy(rpcFailureMessages, func(fragment string) bool { return strings.Contains(message, fragment) })
}
