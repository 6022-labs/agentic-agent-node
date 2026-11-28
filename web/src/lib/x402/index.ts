import { BrowserProvider, type Eip1193Provider } from "ethers"

import {
  ASSET_TRANSFER_METHOD_PERMIT2,
  type PaymentReceiveRule,
} from "@/models/payment-receive-policy"

import { buildEip3009PaymentHeader } from "./eip3009"
import { buildPermit2PaymentHeader } from "./permit2"

// DEFAULT_MAX_TIMEOUT_SECONDS is the default seller cap on a signature's life, used when the 402 names none.
export const DEFAULT_MAX_TIMEOUT_SECONDS = 60
// VALID_AFTER_SKEW_SECONDS backdates validAfter so a wallet clock slightly ahead still validates.
const VALID_AFTER_SKEW_SECONDS = 60

function chainIdOf(network: string): number {
  const chainId = Number(network.replace("eip155:", ""))
  if (!Number.isInteger(chainId) || chainId <= 0) {
    throw new Error(`unsupported x402 network: ${network}`)
  }
  return chainId
}

// Signs an x402 "exact" payment for the rule (value "0" = free, never settled)
// and returns the PAYMENT-SIGNATURE header. Each signature is single-use, so it
// is never cached. assetTransferMethod selects EIP-3009 vs Permit2.
export async function getX402PaymentHeader(
  wallet: Eip1193Provider,
  payerAddress: string,
  rule: PaymentReceiveRule,
  value: string = "0",
  maxTimeoutSeconds: number = DEFAULT_MAX_TIMEOUT_SECONDS
): Promise<string> {
  const nowSeconds = Math.floor(Date.now() / 1000)
  const validAfter = nowSeconds - VALID_AFTER_SKEW_SECONDS
  const validBefore = nowSeconds + maxTimeoutSeconds
  const chainId = chainIdOf(rule.network)

  const provider = new BrowserProvider(wallet)
  const signer = await provider.getSigner()

  return rule.assetTransferMethod === ASSET_TRANSFER_METHOD_PERMIT2
    ? await buildPermit2PaymentHeader(
        signer,
        payerAddress,
        rule,
        value,
        chainId,
        validAfter,
        validBefore,
        maxTimeoutSeconds
      )
    : await buildEip3009PaymentHeader(
        signer,
        payerAddress,
        rule,
        value,
        chainId,
        validAfter,
        validBefore,
        maxTimeoutSeconds
      )
}

// maxTimeoutSecondsFrom reads the seller's cap for network out of a 402 body, else the default.
export function maxTimeoutSecondsFrom(
  paymentRequired: unknown,
  network: string
): number {
  const accepts = (paymentRequired as { accepts?: unknown } | undefined)
    ?.accepts
  if (!Array.isArray(accepts)) return DEFAULT_MAX_TIMEOUT_SECONDS
  const match = accepts.find(
    (accept): accept is { network: string; maxTimeoutSeconds: number } =>
      typeof accept === "object" &&
      accept !== null &&
      (accept as { network?: unknown }).network === network &&
      typeof (accept as { maxTimeoutSeconds?: unknown }).maxTimeoutSeconds ===
        "number" &&
      (accept as { maxTimeoutSeconds: number }).maxTimeoutSeconds > 0
  )
  return match?.maxTimeoutSeconds ?? DEFAULT_MAX_TIMEOUT_SECONDS
}
