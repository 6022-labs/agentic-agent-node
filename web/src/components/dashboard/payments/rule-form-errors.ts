import axios from "axios"

import { isPlainAddressPattern } from "@/lib/token-format"

const hasConflictCode = (error: unknown, code: string): boolean =>
  axios.isAxiosError(error) &&
  error.response?.status === 409 &&
  (error.response.data as { code?: string } | undefined)?.code === code

// isAssetTaken reports the runtime's refusal of a second rule on one token.
export const isAssetTaken = (error: unknown): boolean =>
  hasConflictCode(error, "asset_already_has_rule")

// isNotMintedError reports the runtime refusing a policy before the agent is minted.
export const isNotMintedError = (error: unknown): boolean =>
  hasConflictCode(error, "agent_not_minted")

// toFormField maps a runtime error path ("config.asset", "windows[0].maxAmount") to a rendered control, else null.
export function toFormField<Field extends string>(
  path: string,
  fields: readonly string[]
): Field | null {
  const field = path.replace(/^config\./, "").replace(/\[(\d+)\]/g, ".$1")
  return fields.includes(field.split(".")[0]) ? (field as Field) : null
}

// firstErrorMessage digs through nested react-hook-form errors for the first message.
export function firstErrorMessage(error: unknown): string | undefined {
  if (typeof error !== "object" || error === null) return undefined
  const message = (error as { message?: unknown }).message
  if (typeof message === "string" && message.length > 0) return message
  for (const [key, value] of Object.entries(error)) {
    if (key === "ref") continue
    const nested = firstErrorMessage(value)
    if (nested) return nested
  }
  return undefined
}

// normalizePattern lowercases a plain address, as the runtime stores and matches it.
export const normalizePattern = (pattern: string): string =>
  isPlainAddressPattern(pattern) ? pattern.toLowerCase() : pattern

// isValidPattern mirrors the runtime's check that a pattern compiles; RE2 may still refuse rare syntax.
export const isValidPattern = (pattern: string): boolean => {
  try {
    new RegExp(pattern)
    return true
  } catch {
    return false
  }
}

// hasUppercaseHex flags a regex that can never match: the runtime lowercases the address first.
export const hasUppercaseHex = (pattern: string): boolean =>
  !isPlainAddressPattern(pattern) && /0x[0-9a-fA-F]*[A-F]/.test(pattern)
