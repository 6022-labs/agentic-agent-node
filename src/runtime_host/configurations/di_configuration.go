package configurations

import (
	agent_access_configurations "github.com/6022-labs/agentic-agent-node/src/agent_access/configurations"
	agent_access_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/agent_access_mvc/configurations"
	agent_identity_configurations "github.com/6022-labs/agentic-agent-node/src/agent_identity/configurations"
	agent_identity_access_configurations "github.com/6022-labs/agentic-agent-node/src/agent_identity_access/configurations"
	agent_identity_blockchain_configurations "github.com/6022-labs/agentic-agent-node/src/agent_identity_blockchain/configurations"
	agent_identity_http_ipfs_configurations "github.com/6022-labs/agentic-agent-node/src/agent_identity_http_ipfs/configurations"
	agent_identity_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/agent_identity_mvc/configurations"
	agent_job_configurations "github.com/6022-labs/agentic-agent-node/src/agent_job/configurations"
	agent_job_reasoning_configurations "github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/configurations"
	agent_knowledge_configurations "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/configurations"
	agent_knowledge_access_configurations "github.com/6022-labs/agentic-agent-node/src/agent_knowledge_access/configurations"
	agent_knowledge_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/agent_knowledge_mvc/configurations"
	agent_payment_configurations "github.com/6022-labs/agentic-agent-node/src/agent_payment/configurations"
	agent_payment_blockchain_configurations "github.com/6022-labs/agentic-agent-node/src/agent_payment_blockchain/configurations"
	agent_payment_http_x402_configurations "github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/configurations"
	agent_payment_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/agent_payment_mvc/configurations"
	agent_reasoning_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/configurations"
	agent_reasoning_http_a2a_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_a2a/configurations"
	agent_reasoning_http_inference_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_inference/configurations"
	agent_reasoning_http_mcp_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/configurations"
	agent_reasoning_job_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_job/configurations"
	agent_reasoning_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_mvc/configurations"
	agent_reasoning_os_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_os/configurations"
	agent_reasoning_self_tools_configurations "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_self_tools/configurations"
	runtime_common_configurations "github.com/6022-labs/agentic-agent-node/src/runtime_common/configurations"
	runtime_common_mvc_configurations "github.com/6022-labs/agentic-agent-node/src/runtime_common_mvc/configurations"
	runtime_db_configurations "github.com/6022-labs/agentic-agent-node/src/runtime_db/configurations"
	runtime_vault_configurations "github.com/6022-labs/agentic-agent-node/src/runtime_vault/configurations"

	"github.com/6022-labs/agentic-agent-node/src/common/settings"
	"github.com/knadh/koanf/v2"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

func ConfigureDI(config *koanf.Koanf) *dig.Container {
	container := dig.New()

	if err := container.Provide(func(logger *zap.Logger, k *koanf.Koanf) *settings.HostSettings {
		return settings.NewHostSettings(logger, k, "runtime_host", 5400)
	}); err != nil {
		panic(err)
	}
	if err := container.Provide(func() *koanf.Koanf {
		return config
	}); err != nil {
		panic(err)
	}

	runtime_vault_configurations.AddRuntimeVaultConfiguration(container)
	agent_identity_blockchain_configurations.AddAgentIdentityBlockchainConfiguration(container)
	agent_identity_configurations.AddAgentIdentityConfiguration(container)
	agent_identity_http_ipfs_configurations.AddAgentIdentityHttpIpfsConfiguration(container)
	agent_reasoning_http_inference_configurations.AddAgentReasoningHttpInferenceConfiguration(container)
	agent_reasoning_http_mcp_configurations.AddAgentReasoningHttpMcpConfiguration(container)
	agent_reasoning_http_a2a_configurations.AddAgentReasoningHttpA2AConfiguration(container)
	agent_reasoning_os_configurations.AddAgentReasoningOsConfiguration(container)
	agent_reasoning_configurations.AddAgentReasoningConfiguration(container)
	agent_reasoning_job_configurations.AddAgentReasoningJobConfiguration(container)
	runtime_db_configurations.AddRuntimeDbConfiguration(container)
	agent_knowledge_configurations.AddAgentKnowledgeConfiguration(container)
	agent_payment_blockchain_configurations.AddAgentPaymentBlockchainConfiguration(container)
	agent_payment_http_x402_configurations.AddAgentPaymentHttpX402Configuration(container)
	agent_payment_configurations.AddAgentPaymentConfiguration(container)
	agent_payment_mvc_configurations.AddAgentPaymentMvcConfiguration(container)
	agent_identity_mvc_configurations.AddAgentIdentityMvcConfiguration(container)
	runtime_common_configurations.AddRuntimeCommonConfiguration(container)
	runtime_common_mvc_configurations.AddRuntimeCommonMvcConfiguration(container)
	agent_knowledge_mvc_configurations.AddAgentKnowledgeMvcConfiguration(container)
	agent_reasoning_mvc_configurations.AddAgentReasoningMvcConfiguration(container)
	agent_reasoning_self_tools_configurations.AddAgentReasoningSelfToolsConfiguration(container)
	agent_job_configurations.AddAgentJobConfiguration(container)
	agent_job_reasoning_configurations.AddAgentJobReasoningConfiguration(container)
	agent_access_configurations.AddAgentAccessConfiguration(container)
	agent_access_mvc_configurations.AddAgentAccessMvcConfiguration(container)
	agent_identity_access_configurations.AddAgentIdentityAccessConfiguration(container)
	agent_knowledge_access_configurations.AddAgentKnowledgeAccessConfiguration(container)

	return container
}
