package settings

import (
	"sort"
	"strconv"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const PaymentReceiveSettingsKey = "payment.receive"

const paymentFacilitatorsSettingsKey = PaymentReceiveSettingsKey + ".facilitators"

// legacyPaymentReceiveSettingsKey is refused loudly; keeping it would silently settle nothing.
const legacyPaymentReceiveSettingsKey = "payment.facilitators"

// defaultMaxTimeoutSeconds bounds signatures on a network with no facilitator, which only free prices accept.
const defaultMaxTimeoutSeconds = 60

// SettlementMarginSeconds is left between a paid turn's deadline and its signature's expiry to settle (up to 75 s).
const SettlementMarginSeconds = 90

// PaymentFacilitator is one network's x402 facilitator; the timeout is network-level.
type PaymentFacilitator struct {
	Network           string `koanf:"-"`
	BaseUrl           string `koanf:"base_url"`
	MaxTimeoutSeconds int    `koanf:"max_timeout_seconds"`
}

// PaymentReceiveSettings mirrors payment.receive.
type PaymentReceiveSettings struct {
	Facilitators PaymentFacilitatorsSettings
}

// PaymentFacilitatorsSettings holds the x402 facilitators by CAIP-2 network; each needs an EVM chain RPC.
type PaymentFacilitatorsSettings map[string]PaymentFacilitator

func NewPaymentReceiveSettings(
	logger *zap.Logger,
	k *koanf.Koanf,
	evmChainsSettings *EvmChainsSettings,
	inferenceLoopSettings *InferenceLoopSettings,
) *PaymentReceiveSettings {
	return &PaymentReceiveSettings{
		Facilitators: NewPaymentFacilitatorsSettings(logger, k, evmChainsSettings, inferenceLoopSettings),
	}
}

func NewPaymentFacilitatorsSettings(
	logger *zap.Logger,
	k *koanf.Koanf,
	evmChainsSettings *EvmChainsSettings,
	inferenceLoopSettings *InferenceLoopSettings,
) PaymentFacilitatorsSettings {
	if k.Exists(legacyPaymentReceiveSettingsKey) {
		logger.Fatal(
			"payment.facilitators moved to payment.receive.facilitators; " +
				"rename PAYMENT__FACILITATORS__* to PAYMENT__RECEIVE__FACILITATORS__*",
		)
	}

	configByChainId := map[string]*PaymentFacilitator{}
	if err := k.UnmarshalWithConf(
		paymentFacilitatorsSettingsKey,
		&configByChainId,
		koanf.UnmarshalConf{Tag: "koanf"},
	); err != nil {
		logger.Fatal("failed to unmarshal payment facilitators settings", zap.Error(err))
	}

	// A paid turn settles after its inference, so its signature must outlive the longest turn.
	turnMaxTimeoutSeconds := inferenceLoopSettings.MaxDurationSeconds + SettlementMarginSeconds

	settings := PaymentFacilitatorsSettings{}
	for chainIdKey, facilitator := range configByChainId {
		chainIdKey = strings.TrimSpace(chainIdKey)
		if facilitator == nil {
			logger.Fatal("payment facilitator config is nil", zap.String("chainId", chainIdKey))
		}
		baseUrl := strings.TrimRight(strings.TrimSpace(facilitator.BaseUrl), "/")
		if len(chainIdKey) == 0 || len(baseUrl) == 0 {
			logger.Fatal("payment facilitator needs a chain id key and base_url", zap.String("chainId", chainIdKey))
		}

		// Config keys by bare chain id like blockchain.evm_chains; the domain matches on CAIP-2.
		chainId, err := strconv.ParseUint(chainIdKey, 10, 64)
		if err != nil || chainId == 0 {
			logger.Fatal(
				"payment facilitator key must be a numeric chain id, e.g. 80002",
				zap.String("chainId", chainIdKey),
			)
		}
		if !evmChainsSettings.Has(chainIdKey) {
			logger.Fatal(
				"payment facilitator has no matching RPC in blockchain.evm_chains; add the chain or drop the facilitator",
				zap.String("chainId", chainIdKey),
			)
		}

		maxTimeoutSeconds := facilitator.MaxTimeoutSeconds
		if maxTimeoutSeconds <= 0 {
			maxTimeoutSeconds = turnMaxTimeoutSeconds
		}
		// Not raised: the operator chose it, but a paid turn running past it fails to settle and its work is lost.
		if maxTimeoutSeconds < turnMaxTimeoutSeconds {
			logger.Warn(
				"payment facilitator max_timeout_seconds is below inference_loop.max_duration_seconds plus "+
					"the settlement margin, so a paid turn running that long fails to settle",
				zap.String("chainId", chainIdKey),
				zap.Int("max_timeout_seconds", maxTimeoutSeconds),
				zap.Int("inference_loop.max_duration_seconds", inferenceLoopSettings.MaxDurationSeconds),
			)
		}
		settings[helpers.FormatCaip2(chainId)] = PaymentFacilitator{
			BaseUrl:           baseUrl,
			MaxTimeoutSeconds: maxTimeoutSeconds,
		}
	}

	return settings
}

// BaseUrlFor returns the facilitator base URL for a network, if configured.
func (s PaymentFacilitatorsSettings) BaseUrlFor(network string) (string, bool) {
	facilitator, ok := s[network]
	return facilitator.BaseUrl, ok
}

// MaxTimeoutSecondsFor is the longest a signature on the network may live; no facilitator means the default.
func (s PaymentFacilitatorsSettings) MaxTimeoutSecondsFor(network string) int {
	if facilitator, ok := s[network]; ok {
		return facilitator.MaxTimeoutSeconds
	}
	return defaultMaxTimeoutSeconds
}

// Networks lists the configured networks, sorted (map iteration is unordered).
func (s PaymentFacilitatorsSettings) Networks() []string {
	networks := make([]string, 0, len(s))
	for network := range s {
		networks = append(networks, network)
	}
	sort.Strings(networks)
	return networks
}

// Entries lists the facilitators in sorted-network order, each tagged with its network.
func (s PaymentFacilitatorsSettings) Entries() []PaymentFacilitator {
	networks := s.Networks()
	entries := make([]PaymentFacilitator, len(networks))
	for i, network := range networks {
		facilitator := s[network]
		facilitator.Network = network
		entries[i] = facilitator
	}
	return entries
}
