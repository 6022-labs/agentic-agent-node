import React from "react"

import type { Erc20Info, Erc20Lookup } from "@/lib/erc20"
import { MAX_UINT256, isZeroAmount, parseTokenAmount } from "@/lib/token-format"

import { useErc20Lookup } from "./use-erc20-lookup"

// AmountMode is how amounts are typed: token units when the decimals are known, else atomic units.
export type AmountMode = "token" | "atomic"

type TokenRef = { network: string; asset: string }

// A comma is read as the decimal point; anything else is refused, never silently dropped.
const TOKEN_AMOUNT = /^\d*\.?\d*$/
const ATOMIC_AMOUNT = /^\d*$/

export type TokenAmountUnits = {
  lookup: Erc20Lookup
  mode: AmountMode
  // ready is false until the token lookup settles and stored amounts are converted.
  ready: boolean
  // info converts token units: the live lookup, else the edited rule's own token while unchanged.
  info: Erc20Info | null
  unitsLabel: string
  accept: (value: string) => { value: string } | { error: string }
  toAtomic: (amount: string) => { atomic: string } | { error: string }
  hint: (amount: string) => string | undefined
}

type Params = {
  token: TokenRef
  // stored is the edited rule's token; its amounts start atomic until onStoredUnits converts them.
  stored?: TokenRef
  amountsEmpty: boolean
  onStoredUnits: (info: Erc20Info | null) => void
}

const sameToken = (left: TokenRef, right: TokenRef): boolean =>
  left.network === right.network &&
  left.asset.trim().toLowerCase() === right.asset.trim().toLowerCase()

// useTokenAmountUnits decides how a rule form's amounts are typed, checked and converted to atomic units.
export function useTokenAmountUnits({
  token,
  stored,
  amountsEmpty,
  onStoredUnits,
}: Params): TokenAmountUnits {
  const lookup = useErc20Lookup(token.network, token.asset)
  // Stored amounts convert with the rule's own token, whatever is typed in the token field meanwhile.
  const storedLookup = useErc20Lookup(stored?.network, stored?.asset)
  const liveInfo = lookup.status === "found" ? lookup.info : null

  // Amounts wait for a settled lookup; the mode then stays fixed until every amount is cleared.
  const [lockedMode, setLockedMode] = React.useState<AmountMode | null>(null)
  const [initDone, setInitDone] = React.useState(stored === undefined)
  const mode: AmountMode = !initDone
    ? "atomic"
    : (lockedMode ?? (liveInfo ? "token" : "atomic"))
  const lookupSettled = lookup.status !== "idle" && lookup.status !== "loading"
  const ready = lookupSettled && initDone

  const initialized = React.useRef(false)
  React.useEffect(() => {
    if (!stored || initialized.current) return
    if (storedLookup.status === "idle" || storedLookup.status === "loading") {
      return
    }
    initialized.current = true
    const storedInfo =
      storedLookup.status === "found" ? storedLookup.info : null
    onStoredUnits(storedInfo)
    setLockedMode(storedInfo ? "token" : "atomic")
    setInitDone(true)
  }, [stored, storedLookup, onStoredUnits])

  // Clearing every amount lets the mode follow the lookup again, so a token change never gets stuck.
  React.useEffect(() => {
    if (amountsEmpty && lockedMode !== null) setLockedMode(null)
  }, [amountsEmpty, lockedMode])

  // An unchanged token falls back to its stored decimals, so a failed live lookup never blocks saving.
  const info =
    liveInfo ??
    (stored && sameToken(token, stored) && storedLookup.status === "found"
      ? storedLookup.info
      : null)

  const accept = (value: string): { value: string } | { error: string } => {
    const normalized = mode === "token" ? value.replace(/,/g, ".") : value
    if (!(mode === "token" ? TOKEN_AMOUNT : ATOMIC_AMOUNT).test(normalized)) {
      return {
        error:
          mode === "token"
            ? "Digits and one decimal point only"
            : "Digits only",
      }
    }
    if (lockedMode === null) setLockedMode(mode)
    return { value: normalized }
  }

  const toAtomic = (amount: string): { atomic: string } | { error: string } => {
    const trimmed = amount.trim()
    if (isZeroAmount(trimmed)) return { atomic: "0" }
    let parsed: string | null
    if (mode === "atomic") {
      if (!/^\d+$/.test(trimmed)) return { error: "Whole atomic units only" }
      parsed = BigInt(trimmed).toString()
    } else {
      if (!info) {
        return {
          error:
            "The token's decimals are unknown; clear the amounts to enter atomic units",
        }
      }
      parsed = parseTokenAmount(trimmed, info.decimals)
      if (!parsed) {
        return {
          error: `Too many decimal places for $${info.symbol} (max ${info.decimals})`,
        }
      }
    }
    if (BigInt(parsed) > MAX_UINT256) {
      return {
        error: "Too large for a token amount (max 2^256-1 atomic units)",
      }
    }
    return { atomic: parsed }
  }

  // hint tells what a typed amount means once converted; empty and zero amounts are the caller's to word.
  const hint = (amount: string): string | undefined => {
    if (!ready) {
      return lookup.status === "loading" || !initDone
        ? "Looking up the token…"
        : "Enter the token contract first."
    }
    if (amount.trim().length === 0 || isZeroAmount(amount)) return undefined
    if (mode === "atomic") return "Atomic units (token decimals unknown)"
    if (!info) {
      return "The token's decimals are unknown; clear the amounts to enter atomic units."
    }
    const atomic = parseTokenAmount(amount, info.decimals)
    return atomic
      ? `${atomic} atomic units`
      : `Up to ${info.decimals} decimal places`
  }

  const unitsLabel =
    mode === "atomic" ? " (atomic units)" : info ? ` ($${info.symbol})` : ""

  return {
    lookup,
    mode,
    ready,
    info,
    unitsLabel,
    accept,
    toAtomic,
    hint,
  }
}
