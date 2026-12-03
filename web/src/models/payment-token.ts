// PaymentToken is an ERC-20's metadata as the node reads it through its own RPC.
export type PaymentToken = {
  name: string
  symbol: string
  decimals: number
  assetTransferMethod: string
}
