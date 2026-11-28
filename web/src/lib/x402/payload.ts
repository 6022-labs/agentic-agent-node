import {
  ASSET_TRANSFER_METHOD_EIP3009,
  type PaymentReceiveRule,
} from "@/models/payment-receive-policy"

// Encodes an x402 v2 PAYMENT-SIGNATURE: accepted names the requirements the payer signed for.
export function encodePaymentPayload(
  rule: PaymentReceiveRule,
  value: string,
  maxTimeoutSeconds: number,
  payload: Record<string, unknown>
): string {
  const extra: Record<string, string> = {
    assetTransferMethod:
      rule.assetTransferMethod ?? ASSET_TRANSFER_METHOD_EIP3009,
  }
  if (rule.eip712Name) extra.name = rule.eip712Name
  if (rule.eip712Version) extra.version = rule.eip712Version

  return btoa(
    JSON.stringify({
      x402Version: 2,
      accepted: {
        scheme: "exact",
        network: rule.network,
        amount: value,
        asset: rule.asset,
        payTo: rule.payTo,
        maxTimeoutSeconds,
        extra,
      },
      payload,
    })
  )
}
