import React from "react"

import { knownToken, type TokenUnits } from "@/lib/token-format"

import { resolvePaymentToken } from "./use-erc20-lookup"

// One lookup per token for the whole page, however many cells show it.
const lookups = new Map<string, Promise<TokenUnits | null>>()

const lookup = (network: string, asset: string): Promise<TokenUnits | null> => {
  const key = `${network}:${asset.toLowerCase()}`
  let pending = lookups.get(key)
  if (!pending) {
    pending = resolvePaymentToken(network, asset).then((result) => {
      // A failed lookup is not cached, so a transient RPC error can be retried.
      if (result.status !== "found") {
        lookups.delete(key)
        return null
      }
      return { symbol: result.info.symbol, decimals: result.info.decimals }
    })
    lookups.set(key, pending)
  }
  return pending
}

// useTokenInfo resolves a rule token's symbol and decimals: the known list first, then the node.
export function useTokenInfo(
  network: string,
  asset: string
): TokenUnits | undefined {
  const known = knownToken(network, asset)
  const key = `${network}:${asset.toLowerCase()}`
  // Keyed by token, so a row edited onto another token never keeps the old one's units.
  const [resolved, setResolved] = React.useState<{
    key: string
    token: TokenUnits
  }>()

  React.useEffect(() => {
    if (known) return
    let stale = false
    lookup(network, asset).then((info) => {
      if (!stale && info) setResolved({ key, token: info })
    })
    return () => {
      stale = true
    }
  }, [known, network, asset, key])

  return known ?? (resolved?.key === key ? resolved.token : undefined)
}
