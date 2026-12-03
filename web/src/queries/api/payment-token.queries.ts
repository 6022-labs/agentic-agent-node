import axios from "axios"

import type { PaymentToken } from "@/models/payment-token"

// GET /config/payment-tokens — 400 on field "network" (no RPC) or "asset" (no ERC-20), 502 when the RPC is down.
export const getPaymentToken = async (network: string, asset: string) => {
  return await axios.get<PaymentToken>("/config/payment-tokens", {
    params: { network, asset },
    timeout: 10_000,
  })
}
