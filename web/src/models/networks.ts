// Display names for the EVM networks the console knows; the selectable ones come from the runtime's config.
export type EvmNetwork = {
  // CAIP-2 identifier, e.g. "eip155:80002".
  id: string
  name: string
  // Testnet chains resolve ENS via the Sepolia app, mainnet via the live one.
  testnet: boolean
}

export const EVM_NETWORKS: EvmNetwork[] = [
  {
    id: "eip155:1",
    name: "Ethereum",
    testnet: false,
  },
  {
    id: "eip155:137",
    name: "Polygon",
    testnet: false,
  },
  {
    id: "eip155:8453",
    name: "Base",
    testnet: false,
  },
  {
    id: "eip155:42161",
    name: "Arbitrum One",
    testnet: false,
  },
  {
    id: "eip155:11155111",
    name: "Ethereum Sepolia",
    testnet: true,
  },
  {
    id: "eip155:80002",
    name: "Polygon Amoy",
    testnet: true,
  },
  {
    id: "eip155:84532",
    name: "Base Sepolia",
    testnet: true,
  },
  {
    id: "eip155:421614",
    name: "Arbitrum Sepolia",
    testnet: true,
  },
  {
    id: "eip155:5115",
    name: "Citrea Testnet",
    testnet: true,
  },
  {
    id: "eip155:99999",
    name: "ADI Testnet",
    testnet: true,
  },
]

export function findEvmNetwork(id: string): EvmNetwork | undefined {
  return EVM_NETWORKS.find((network) => network.id === id)
}
