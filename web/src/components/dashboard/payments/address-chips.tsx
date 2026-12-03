import { Boxes, Globe } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import type { PaymentReceiveRulePriceCollection } from "@/models/payment-receive-policy"
import { ANY_PATTERN, audienceLabel, formatNetwork } from "@/lib/token-format"

// AudienceBadge folds a pattern list into one badge; its tooltip lists every pattern.
export function AudienceBadge({
  patterns,
  anyoneLabel = "anyone",
  noun,
}: {
  patterns: string[]
  anyoneLabel?: string
  // noun names what the list holds, for the screen-reader label ("callers", "payees").
  noun: string
}) {
  if (patterns.includes(ANY_PATTERN)) {
    return (
      <Badge>
        <Globe />
        {anyoneLabel}
      </Badge>
    )
  }
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          aria-label={`Show all ${patterns.length} ${noun}`}
        >
          <Badge variant="outline" className="font-mono">
            {audienceLabel(patterns, anyoneLabel)}
          </Badge>
        </button>
      </TooltipTrigger>
      <TooltipContent className="block max-w-sm p-2">
        <ul className="max-h-60 space-y-0.5 overflow-y-auto font-mono text-xs select-text">
          {patterns.map((pattern, index) => (
            <li key={`${pattern}-${index}`} className="break-all">
              {pattern}
            </li>
          ))}
        </ul>
      </TooltipContent>
    </Tooltip>
  )
}

// CollectionsBadge folds a price's collections into one badge with a tooltip list.
export function CollectionsBadge({
  collections,
}: {
  collections: PaymentReceiveRulePriceCollection[]
}) {
  if (collections.length === 0) return null
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          aria-label={`Show all ${collections.length} collections`}
        >
          <Badge variant="outline">
            <Boxes />
            {collections.length === 1
              ? "1 collection"
              : `${collections.length} collections`}
          </Badge>
        </button>
      </TooltipTrigger>
      <TooltipContent className="block max-w-sm p-2">
        <ul className="max-h-60 space-y-0.5 overflow-y-auto font-mono text-xs select-text">
          {collections.map((collection) => (
            <li
              key={`${collection.network}:${collection.address}`}
              className="break-all"
            >
              {collection.address} ({formatNetwork(collection.network)})
            </li>
          ))}
        </ul>
      </TooltipContent>
    </Tooltip>
  )
}
