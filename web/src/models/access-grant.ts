export type AccessScope =
  "identity" | "llm" | "tools" | "memory" | "payments" | "access"

export type AccessLevel = "read" | "write"

// Permissions maps each opened scope to its level; an absent scope is closed.
export type Permissions = Partial<Record<AccessScope, AccessLevel>>

export type AccessGrantKind = "wallet" | "api_key"

// owner and agent are the node's own wallets; every grant made here is a member.
export type AccessGrantRole = "owner" | "agent" | "member"

export const ACCESS_SCOPES: {
  value: AccessScope
  label: string
  description: string
}[] = [
  {
    value: "identity",
    label: "Identity",
    description: "On-chain identity, soul and guidance",
  },
  { value: "llm", label: "LLM", description: "Provider, model and API key" },
  {
    value: "tools",
    label: "Tools",
    description: "Built-in tools and MCP connections",
  },
  {
    value: "memory",
    label: "Memory",
    description: "Every conversation of the agent, whoever held it",
  },
  {
    value: "payments",
    label: "Payments",
    description: "What callers pay and what the agent may spend",
  },
  {
    value: "access",
    label: "Access",
    description: "This page: wallets and API keys",
  },
]

// The caller's own access; role is empty before mint, when any wallet may act.
export type MyAccess = {
  callerId: string
  kind: AccessGrantKind
  role: AccessGrantRole | ""
  permissions: Permissions
  minted: boolean
}

export type AccessGrant = {
  id: string
  kind: AccessGrantKind
  role: AccessGrantRole
  name: string
  address?: string
  keyPrefix?: string
  expiresAt?: string
  permissions: Permissions
  createdBy?: string
  createdAt: string
  updatedAt: string
}

export type ListAccessGrantsResponse = {
  grants: AccessGrant[]
}

export type UpdateAccessGrantRequest = {
  name: string
  permissions: Permissions
}

export type CreateAccessGrantRequest = UpdateAccessGrantRequest & {
  kind: AccessGrantKind
  address?: string
  // Fixed at creation; null never expires.
  expiresAt: string | null
}

// apiKey is the key itself, returned this once only.
export type CreateAccessGrantResponse = AccessGrant & {
  apiKey?: string
}

// allows reports whether permissions open scope at level; write includes read.
export const allows = (
  permissions: Permissions,
  scope: AccessScope,
  level: AccessLevel
) => permissions[scope] === "write" || permissions[scope] === level

// isSystemGrant reports the owner and agent wallets, which nobody can change here.
export const isSystemGrant = (grant: AccessGrant) =>
  grant.role === "owner" || grant.role === "agent"
