import React from "react"

import { extractValidationError } from "@/lib/api-errors"
import type { Erc20Lookup } from "@/lib/erc20"
import { knownToken } from "@/lib/token-format"
import { getPaymentToken } from "@/queries/api/payment-token.queries"

const evmAddress = /^0x[0-9a-fA-F]{40}$/
const caip2Network = /^eip155:\d+$/

// resolvePaymentToken asks the node for a token; a timeout, a 502 or a network error is "unavailable".
export async function resolvePaymentToken(
  network: string,
  asset: string
): Promise<Erc20Lookup> {
  try {
    const { data } = await getPaymentToken(network, asset)
    return {
      status: "found",
      info: { name: data.name, symbol: data.symbol, decimals: data.decimals },
    }
  } catch (error) {
    const validation = extractValidationError(error)
    if (validation) {
      return {
        status: validation.field === "network" ? "unsupported" : "not-found",
      }
    }
    return { status: "unavailable" }
  }
}

// useErc20Lookup resolves token metadata while the operator types; the runtime re-validates it on save.
export function useErc20Lookup(
  rawNetwork: string | undefined,
  rawAsset: string | undefined
): Erc20Lookup {
  const [lookup, setLookup] = React.useState<Erc20Lookup>({ status: "idle" })
  // A pasted address with surrounding spaces must still resolve.
  const network = rawNetwork?.trim()
  const asset = rawAsset?.trim()

  React.useEffect(() => {
    if (!network || !asset) {
      setLookup({ status: "idle" })
      return
    }
    if (!evmAddress.test(asset) || !caip2Network.test(network)) {
      setLookup({ status: "idle" })
      return
    }
    const known = knownToken(network, asset)
    if (known) {
      setLookup({ status: "found", info: { name: "", ...known } })
      return
    }

    setLookup({ status: "loading" })
    let stale = false
    const timer = setTimeout(async () => {
      const next = await resolvePaymentToken(network, asset)
      if (!stale) setLookup(next)
    }, 400)

    return () => {
      stale = true
      clearTimeout(timer)
    }
  }, [network, asset])

  return lookup
}
