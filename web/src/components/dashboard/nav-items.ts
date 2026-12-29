import {
  Brain,
  BrainCircuit,
  Coins,
  Fingerprint,
  KeyRound,
  MessagesSquare,
  Wrench,
  type LucideIcon,
} from "lucide-react"

import type { AccessScope } from "@/models/access-grant"

export type NavItem = {
  title: string
  path: string
  icon: LucideIcon
  // scope a caller needs to read the page; absent means every signed-in wallet.
  scope?: AccessScope
}

export const configureNavItems: NavItem[] = [
  {
    title: "Identity",
    path: "/dashboard/identity",
    icon: Fingerprint,
    scope: "identity",
  },
  {
    title: "LLM",
    path: "/dashboard/llm",
    icon: Brain,
    scope: "llm",
  },
  {
    title: "Tools",
    path: "/dashboard/mcp",
    icon: Wrench,
    scope: "tools",
  },
  {
    title: "Memory",
    path: "/dashboard/memory",
    icon: BrainCircuit,
    scope: "memory",
  },
  {
    title: "Payments",
    path: "/dashboard/payments",
    icon: Coins,
    scope: "payments",
  },
  {
    title: "Access",
    path: "/dashboard/access",
    icon: KeyRound,
    scope: "access",
  },
]

export const testNavItems: NavItem[] = [
  { title: "Playground", path: "/dashboard/playground", icon: MessagesSquare },
]

export const allNavItems = [...configureNavItems, ...testNavItems]

export function navTitleForPath(pathname: string): string {
  return allNavItems.find((item) => item.path === pathname)?.title ?? ""
}
