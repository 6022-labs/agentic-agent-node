export type Erc20Info = {
  name: string
  symbol: string
  decimals: number
}

// Erc20Lookup is the state of a token-metadata resolution, shared by the caller that fetches it and the form.
export type Erc20Lookup =
  | { status: "idle" | "loading" | "not-found" | "unavailable" | "unsupported" }
  | { status: "found"; info: Erc20Info }
