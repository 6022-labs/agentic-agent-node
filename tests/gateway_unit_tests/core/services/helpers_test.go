package services_test

import (
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
)

const (
	siwxRuntimeUrl = "https://agent.example.com"
	siwxRoutePath  = "/a2a"
	siwxUri        = "https://agent.example.com/api/a2a"
	siwxStatement  = "Sign in to call this agent"
)

func siwxJwtSettings() *core_settings.JwtSettings {
	return &core_settings.JwtSettings{SigningKey: "test-signing-key-at-least-32-characters"}
}

func siwxGatewaySettings() *core_settings.GatewaySettings {
	return &core_settings.GatewaySettings{PublicPrefix: "/api"}
}

func siwxAgentIdentitySettings() *identity_settings.AgentIdentitySettings {
	return &identity_settings.AgentIdentitySettings{RuntimeUrl: siwxRuntimeUrl}
}

func siwxSignInWithXSettings() *core_settings.SignInWithXSettings {
	return &core_settings.SignInWithXSettings{ChallengeTtlSeconds: 300, Statement: siwxStatement}
}
