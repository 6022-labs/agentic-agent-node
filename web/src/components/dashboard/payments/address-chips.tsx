import { Boxes, ExternalLink, Globe } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { config } from "@/configs/env"
import {
  EVERYONE_PATTERN,
  type PaymentReceiveRulePriceCollection,
} from "@/models/payment-receive-policy"
import { audienceLabel, formatNetwork } from "@/lib/token-format"

const PAYMENTS_DOCS_URL = `${config.docsBaseUrl}/docs/agent/payments`

// DocsLink points at the payments guide instead of explaining rules inline.
export function DocsLink() {
  return (
    <a
      href={PAYMENTS_DOCS_URL}
      target="_blank"
      rel="noreferrer"
      className="inline-flex items-center gap-1 underline-offset-4 hover:underline"
    >
      Learn more
      <ExternalLink className="size-3" />
    </a>
  )
}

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
  if (patterns.includes(EVERYONE_PATTERN)) {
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
