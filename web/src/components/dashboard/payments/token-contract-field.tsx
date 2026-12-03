import { useFormContext } from "react-hook-form"
import { CircleAlert, CircleCheck, CircleX, Loader2 } from "lucide-react"

import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import type { Erc20Lookup } from "@/lib/erc20"
import { default6022Token, formatNetwork } from "@/lib/token-format"

// TokenFields is the slice of a rule form this field owns.
type TokenFields = { network: string; asset: string }

// TokenContractField renders a rule's network and token contract with the token lookup's state.
export default function TokenContractField({
  networkOptions,
  lookup,
}: {
  networkOptions: string[]
  lookup: Erc20Lookup
}) {
  const form = useFormContext<TokenFields>()

  return (
    <div className="grid items-start gap-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <FormField
        control={form.control}
        name="network"
        render={({ field }) => (
          <FormItem>
            <FormLabel>Network</FormLabel>
            <Select
              value={field.value}
              onValueChange={(next) => {
                // The $6022 default follows the network; a custom token stays as typed.
                const asset = form.getValues("asset").trim().toLowerCase()
                if (
                  asset === "" ||
                  asset === default6022Token(field.value).toLowerCase()
                ) {
                  form.setValue("asset", default6022Token(next))
                }
                field.onChange(next)
              }}
            >
              <FormControl>
                <SelectTrigger className="w-full min-w-0">
                  {/* The trigger's flex layout defeats line-clamp, so a long chain name would overflow. */}
                  <SelectValue
                    className="!block min-w-0 truncate"
                    placeholder="Select a network"
                  />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                {networkOptions.map((id) => (
                  <SelectItem key={id} value={id}>
                    {formatNetwork(id) === id
                      ? id
                      : `${formatNetwork(id)} (${id})`}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        )}
      />
      <FormField
        control={form.control}
        name="asset"
        render={({ field }) => (
          <FormItem>
            <FormLabel>Token contract</FormLabel>
            <FormControl>
              <Input placeholder="0x…" {...field} />
            </FormControl>
            <LookupState lookup={lookup} />
            <FormMessage />
          </FormItem>
        )}
      />
    </div>
  )
}

function LookupState({ lookup }: { lookup: Erc20Lookup }) {
  switch (lookup.status) {
    case "loading":
      return (
        <p className="flex items-center gap-1 text-sm text-muted-foreground">
          <Loader2 className="size-3.5 animate-spin" />
          Looking up the token…
        </p>
      )
    case "found":
      return (
        <p className="flex items-center gap-1 text-sm text-emerald-600 dark:text-emerald-500">
          <CircleCheck className="size-3.5 shrink-0" />
          {lookup.info.name || lookup.info.symbol} (${lookup.info.symbol}) —{" "}
          {lookup.info.decimals} decimals
        </p>
      )
    case "not-found":
      return (
        <p className="flex items-center gap-1 text-sm text-destructive dark:text-red-400">
          <CircleX className="size-3.5 shrink-0" />
          No ERC-20 token answers at this address on this network.
        </p>
      )
    case "unsupported":
      return (
        <p className="flex items-center gap-1 text-sm text-destructive dark:text-red-400">
          <CircleX className="size-3.5 shrink-0" />
          The node has no RPC for this network.
        </p>
      )
    case "unavailable":
      return (
        <p className="flex items-center gap-1 text-sm text-amber-600 dark:text-amber-400">
          <CircleAlert className="size-3.5 shrink-0" />
          Couldn't reach the chain; the node re-checks on save.
        </p>
      )
    case "idle":
      return null
  }
}
