import React from "react"
import { toast } from "sonner"
import { AlertTriangle, Coins, Trash2 } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useAccess } from "@/contexts/access-context"
import { useAgentIdentity } from "@/contexts/agent-identity-context"
import ConfirmDialog from "@/components/dashboard/confirm-dialog"
import EmptyState from "@/components/dashboard/empty-state"
import PaymentReceiveRuleDialog from "@/components/dashboard/payments/dialogs/payment-receive-rule-dialog"
import TokenCell from "@/components/dashboard/payments/token-cell"
import SectionLoadState from "@/components/dashboard/section-load-state"
import {
  isAssetTaken,
  isNotMintedError,
  toFormField,
} from "@/components/dashboard/payments/rule-form-errors"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import {
  AudienceBadge,
  CollectionsBadge,
} from "@/components/dashboard/payments/address-chips"
import { DocsLink } from "@/components/dashboard/docs-link"
import type {
  PaymentReceiveRuleFormField,
  PaymentReceiveRuleFormSchemaType,
} from "@/components/dashboard/payments/forms/payment-receive-rule-form/payment-receive-rule-form-schema"
import {
  isPublicPrice,
  type PaymentReceivePolicy,
  type PaymentReceiveRule,
} from "@/models/payment-receive-policy"
import type { FormCompletionResult } from "@/models/api/validation-error"
import {
  deletePaymentReceivePolicy,
  getPaymentReceivePolicy,
} from "@/queries/api/payment-receive-policy.queries"
import {
  createPaymentReceiveRule,
  deletePaymentReceiveRule,
  listPaymentReceiveRules,
  updatePaymentReceiveRule,
} from "@/queries/api/payment-receive-rule.queries"
import { getFacilitatorNetworks } from "@/configs/app-config"
import { extractErrorMessage, extractValidationError } from "@/lib/api-errors"
import {
  audienceLabel,
  formatTokenAmount,
  type TokenUnits,
} from "@/lib/token-format"
import { truncateEthAddress } from "@/lib/utils"

import HoverHint from "./hover-hint"
import { useTokenInfo } from "./use-token-info"

// MAX_PRICE_LINES keeps a row short; further prices fold into a "+N more prices" badge.
const MAX_PRICE_LINES = 2

// The fields the rule form actually renders; runtime errors on any other
// (defaulted) config field are toasted instead of pinned to a control.
const FORM_FIELDS: Array<keyof PaymentReceiveRuleFormSchemaType> = [
  "name",
  "method",
  "network",
  "asset",
  "payTo",
  "prices",
]

export default function PaymentReceivePolicySection() {
  const { loading: identityLoading, isMinted } = useAgentIdentity()
  const canWrite = useAccess().can("payments", "write")
  const [policy, setPolicy] = React.useState<PaymentReceivePolicy | null>(null)
  const [rules, setRules] = React.useState<PaymentReceiveRule[]>([])
  const [loading, setLoading] = React.useState(true)
  const [loadFailed, setLoadFailed] = React.useState(false)
  const [mutating, setMutating] = React.useState(false)

  const load = React.useCallback(async () => {
    setLoading(true)
    setLoadFailed(false)
    try {
      // Sequential on purpose: both calls lazily materialize the policy server-side.
      const policyResponse = await getPaymentReceivePolicy()
      const rulesResponse = await listPaymentReceiveRules()
      setPolicy(policyResponse.data)
      setRules(rulesResponse.rules)
    } catch (error) {
      setLoadFailed(true)
      setPolicy(null)
      // Pre-mint the runtime refuses the policy; the not-minted state already covers it.
      if (!isNotMintedError(error)) {
        toast.error(extractErrorMessage(error, "Failed to load payment policy"))
      }
    } finally {
      setLoading(false)
    }
  }, [])

  React.useEffect(() => {
    if (isMinted) void load()
  }, [load, isMinted])

  const reloadRules = async () => {
    const { rules } = await listPaymentReceiveRules()
    setRules(rules)
  }

  const toRule = (
    values: PaymentReceiveRuleFormSchemaType
  ): PaymentReceiveRule => ({
    name: values.name,
    method: values.method,
    network: values.network,
    asset: values.asset,
    payTo: values.payTo,
    prices: values.prices.map((row) => ({
      price: row.price,
      addressPatterns: row.addressPatterns,
      collections: row.collections,
    })),
  })

  const onSaveRule =
    (existing?: PaymentReceiveRule) =>
    async (
      values: PaymentReceiveRuleFormSchemaType
    ): Promise<FormCompletionResult<PaymentReceiveRuleFormField, "saved">> => {
      setMutating(true)
      try {
        const rule = toRule(values)
        if (existing?.id) {
          await updatePaymentReceiveRule(existing.id, rule)
        } else {
          await createPaymentReceiveRule(rule)
        }
        toast.success(existing ? "Pricing rule updated" : "Pricing rule added")
        // The rule is saved even if the refresh fails; reporting it as a save failure invites a 409 on retry.
        try {
          await reloadRules()
        } catch (error) {
          toast.error(extractErrorMessage(error, "Failed to refresh the rules"))
        }
        return { result: "saved" }
      } catch (error) {
        if (isAssetTaken(error)) {
          return {
            error: {
              field: "asset",
              message:
                "This token already has a pricing rule — edit that rule to add prices",
            },
          }
        }
        const validation = extractValidationError(error)
        if (validation) {
          const field = toFormField<PaymentReceiveRuleFormField>(
            validation.field,
            FORM_FIELDS
          )
          if (field) {
            return { error: { field, message: validation.message } }
          }
          // A config field with no form control (e.g. a defaulted one): toast
          // it rather than silently swallow the error.
          toast.error(validation.message)
          return {}
        }
        toast.error(
          extractErrorMessage(error, "Failed to save the pricing rule")
        )
        return {}
      } finally {
        setMutating(false)
      }
    }

  const onRemoveRule = async (rule: PaymentReceiveRule) => {
    if (!rule.id) return
    setMutating(true)
    try {
      await deletePaymentReceiveRule(rule.id)
      await reloadRules()
      toast.success("Pricing rule removed")
    } catch (error) {
      toast.error(extractErrorMessage(error, "Failed to remove pricing rule"))
    } finally {
      setMutating(false)
    }
  }

  const onReset = async () => {
    if (mutating) return
    setMutating(true)
    try {
      await deletePaymentReceivePolicy()
      await load()
      toast.success("Receive policy reset")
    } catch (error) {
      toast.error(
        extractErrorMessage(error, "Failed to reset the receive policy")
      )
    } finally {
      setMutating(false)
    }
  }

  // Paid prices without a facilitator are never offered; free ones still work.
  const facilitatorNetworks = getFacilitatorNetworks()
  const hasFacilitator = (rule: PaymentReceiveRule) =>
    facilitatorNetworks.includes(rule.network)
  const hasUnsettleablePrice = (rule: PaymentReceiveRule) =>
    !hasFacilitator(rule) && rule.prices.some((row) => row.price !== "0")
  // A free price for anyone lets every caller in, so nobody is ever asked to pay.
  const freeForAnyone = rules.some((rule) =>
    rule.prices.some((row) => isPublicPrice(row) && row.price === "0")
  )
  const acceptingPayments =
    !freeForAnyone &&
    rules.some(
      (rule) =>
        hasFacilitator(rule) &&
        rule.prices.some((row) => isPublicPrice(row) && row.price !== "0")
    )

  const notMinted = !identityLoading && !isMinted

  return (
    <Card className="lg:h-full lg:min-h-0 lg:overflow-hidden">
      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <div>
            <CardTitle>Receive policy</CardTitle>
            <CardDescription>
              What callers pay the agent per call.{" "}
              <DocsLink page="agent/payments" />
            </CardDescription>
          </div>
          <Badge variant={acceptingPayments ? "default" : "secondary"}>
            {acceptingPayments
              ? "accepting payments"
              : freeForAnyone
                ? "free for anyone"
                : "private access only"}
          </Badge>
        </div>
      </CardHeader>
      <CardContent className="space-y-3 lg:flex lg:min-h-0 lg:flex-1 lg:flex-col">
        <SectionLoadState
          notMinted={notMinted}
          notMintedDescription="The payment policy is created once the agent's on-chain identity is minted."
          failed={loadFailed && !loading}
          failedTitle="Couldn't load the receive policy"
          onRetry={() => void load()}
          ready={!loading && policy !== null}
        >
          {policy ? (
            <>
              {canWrite ? (
                <div className="flex items-center justify-end gap-2">
                  <PaymentReceiveRuleDialog
                    agentWalletAddress={policy.agentWalletAddress}
                    onSave={onSaveRule()}
                  />
                </div>
              ) : null}
              {rules.length === 0 ? (
                <EmptyState
                  icon={Coins}
                  title="No pricing rules"
                  description="Nobody can call this agent. Add a free rule for your wallet, or a public price for everyone."
                />
              ) : (
                <div className="max-h-[28rem] overflow-y-auto lg:max-h-none lg:min-h-0 lg:flex-1">
                  <Table>
                    <TableHeader className="sticky top-0 z-10 bg-card">
                      <TableRow>
                        <TableHead>Pricing rule</TableHead>
                        <TableHead>Token</TableHead>
                        <TableHead>Prices per call</TableHead>
                        <TableHead>Paid to</TableHead>
                        <TableHead className="w-20" />
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {rules.map((rule) => (
                        <TableRow key={rule.id}>
                          <TableCell className="font-medium">
                            {/* A td ignores max-width in auto table layout, so the inner block truncates. */}
                            <HoverHint
                              className="block max-w-40 truncate"
                              content={rule.name}
                            >
                              {rule.name}
                            </HoverHint>
                          </TableCell>
                          <TableCell className="max-w-40">
                            <TokenCell
                              network={rule.network}
                              asset={rule.asset}
                              badge={
                                hasUnsettleablePrice(rule) ? (
                                  <HoverHint content="No facilitator on this network, so callers aren't offered its paid prices.">
                                    <Badge
                                      variant="destructive"
                                      aria-label="No facilitator on this network, so callers aren't offered its paid prices."
                                    >
                                      <AlertTriangle aria-hidden />
                                    </Badge>
                                  </HoverHint>
                                ) : null
                              }
                            />
                          </TableCell>
                          <TableCell>
                            <PricesCell
                              rule={rule}
                              settleable={hasFacilitator(rule)}
                            />
                          </TableCell>
                          <TableCell>
                            {rule.payTo.toLowerCase() ===
                            policy.agentWalletAddress.toLowerCase() ? (
                              <HoverHint
                                content={
                                  <span className="font-mono break-all">
                                    {rule.payTo}
                                  </span>
                                }
                              >
                                <Badge variant="outline">agent wallet</Badge>
                              </HoverHint>
                            ) : (
                              <HoverHint
                                className="font-mono"
                                content={
                                  <span className="font-mono break-all">
                                    {rule.payTo}
                                  </span>
                                }
                              >
                                {truncateEthAddress(rule.payTo)}
                              </HoverHint>
                            )}
                          </TableCell>
                          <TableCell className="text-right">
                            {canWrite ? (
                              <>
                                <PaymentReceiveRuleDialog
                                  agentWalletAddress={policy.agentWalletAddress}
                                  initialRule={rule}
                                  onSave={onSaveRule(rule)}
                                />
                                <ConfirmDialog
                                  title="Remove this pricing rule?"
                                  description="Callers lose every price of this token — they fall back to other tokens or get refused."
                                  confirmLabel="Remove"
                                  onConfirm={() => onRemoveRule(rule)}
                                >
                                  <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    aria-label={`Remove pricing rule ${rule.name}`}
                                    disabled={mutating}
                                  >
                                    <Trash2 />
                                  </Button>
                                </ConfirmDialog>
                              </>
                            ) : null}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              )}
            </>
          ) : null}
        </SectionLoadState>
      </CardContent>
      {notMinted || !canWrite ? null : (
        <CardFooter className="justify-end">
          <ConfirmDialog
            title="Reset the receive policy?"
            description="The policy goes back to the default: a single free price for the agent wallet and owner."
            confirmLabel="Reset"
            onConfirm={onReset}
          >
            <Button
              type="button"
              variant="destructive"
              size="sm"
              disabled={mutating}
            >
              <Trash2 />
              Reset policy
            </Button>
          </ConfirmDialog>
        </CardFooter>
      )}
    </Card>
  )
}

// PricesCell lists a rule's prices cheapest first, each with one badge for who pays it.
function PricesCell({
  rule,
  settleable,
}: {
  rule: PaymentReceiveRule
  settleable: boolean
}) {
  const token = useTokenInfo(rule.network, rule.asset)
  const rows = [...rule.prices].sort((a, b) => {
    const left = BigInt(a.price)
    const right = BigInt(b.price)
    return left < right ? -1 : left > right ? 1 : 0
  })
  const visible = rows.slice(0, MAX_PRICE_LINES)
  const hidden = rows.slice(MAX_PRICE_LINES)
  return (
    <div className="space-y-1">
      {visible.map((row) => (
        <div key={row.price} className="flex min-w-0 items-center gap-2">
          <PriceLabel price={row.price} token={token} settleable={settleable} />
          {row.addressPatterns.length > 0 ? (
            <AudienceBadge
              patterns={row.addressPatterns}
              anyoneLabel="public"
              noun="callers"
            />
          ) : null}
          <CollectionsBadge collections={row.collections} />
        </div>
      ))}
      {hidden.length > 0 ? (
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              aria-label={`Show ${hidden.length} more prices`}
            >
              <Badge variant="secondary">+{hidden.length} more prices</Badge>
            </button>
          </TooltipTrigger>
          <TooltipContent className="block max-w-sm p-2">
            <ul className="max-h-60 space-y-0.5 overflow-y-auto text-xs select-text">
              {hidden.map((row) => (
                <li key={row.price}>
                  {row.price === "0"
                    ? "free"
                    : formatTokenAmount(row.price, token)}
                  {" — "}
                  {[
                    row.addressPatterns.length > 0
                      ? audienceLabel(row.addressPatterns, "public")
                      : null,
                    row.collections.length > 0
                      ? `${row.collections.length} collection${row.collections.length === 1 ? "" : "s"}`
                      : null,
                  ]
                    .filter(Boolean)
                    .join(", ")}
                </li>
              ))}
            </ul>
          </TooltipContent>
        </Tooltip>
      ) : null}
    </div>
  )
}

function PriceLabel({
  price,
  token,
  settleable,
}: {
  price: string
  token?: TokenUnits
  settleable: boolean
}) {
  if (price === "0") {
    return <Badge variant="secondary">free</Badge>
  }
  if (settleable) {
    return (
      <span className="font-medium">{formatTokenAmount(price, token)}</span>
    )
  }
  return (
    <HoverHint content="No facilitator on this network, so callers aren't offered this price.">
      <Badge variant="destructive">
        <AlertTriangle />
        {formatTokenAmount(price, token)}
      </Badge>
    </HoverHint>
  )
}
