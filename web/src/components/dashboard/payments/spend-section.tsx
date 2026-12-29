import React from "react"
import { toast } from "sonner"
import { AlertTriangle, Trash2, Wallet } from "lucide-react"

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
import ConfirmDialog from "@/components/dashboard/confirm-dialog"
import EmptyState from "@/components/dashboard/empty-state"
import { useAccess } from "@/contexts/access-context"
import { useAgentIdentity } from "@/contexts/agent-identity-context"
import PaymentSpendRuleDialog from "@/components/dashboard/payments/dialogs/payment-spend-rule-dialog"
import TokenCell from "@/components/dashboard/payments/token-cell"
import PatternListEditor from "@/components/dashboard/payments/pattern-list-editor"
import SectionLoadState from "@/components/dashboard/section-load-state"
import {
  isAssetTaken,
  isNotMintedError,
  toFormField,
} from "@/components/dashboard/payments/rule-form-errors"
import { DocsLink } from "@/components/dashboard/docs-link"
import {
  ANY_TRANSFER_METHOD,
  type PaymentSpendRuleFormField,
  type PaymentSpendRuleFormSchemaType,
} from "@/components/dashboard/payments/forms/payment-spend-rule-form/payment-spend-rule-form-schema"
import {
  isUnbounded,
  isUnrestricted,
  type PaymentSpendPolicy,
  type PaymentSpendRule,
  type PaymentSpendRuleWindow,
  WINDOW_PRESETS,
} from "@/models/payment-spend-policy"
import type { FormCompletionResult } from "@/models/api/validation-error"
import {
  deletePaymentSpendPolicy,
  getPaymentSpendPolicy,
  updatePaymentSpendPolicy,
} from "@/queries/api/payment-spend-policy.queries"
import {
  createPaymentSpendRule,
  deletePaymentSpendRule,
  listPaymentSpendRules,
  updatePaymentSpendRule,
} from "@/queries/api/payment-spend-rule.queries"
import { extractErrorMessage, extractValidationError } from "@/lib/api-errors"
import {
  ANY_PATTERN,
  formatAtomicAmount,
  formatNetwork,
  formatTokenAmount,
} from "@/lib/token-format"
import { truncateEthAddress } from "@/lib/utils"

import HoverHint from "./hover-hint"
import { useTokenInfo } from "./use-token-info"

// formatResetsIn is coarse on purpose: the exact second the period rolls is not actionable.
const formatResetsIn = (resetsAt: string): string => {
  const seconds = Math.max(
    0,
    (new Date(resetsAt).getTime() - Date.now()) / 1000
  )
  if (seconds >= 86400) {
    return `${Math.round(seconds / 86400)}d`
  }
  if (seconds >= 3600) {
    return `${Math.round(seconds / 3600)}h`
  }
  return `${Math.max(1, Math.round(seconds / 60))}m`
}

// hasLapsed reports a period past its reset: the runtime only rolls it over on the next payment.
const hasLapsed = (resetsAt: string | undefined): boolean =>
  resetsAt !== undefined && new Date(resetsAt).getTime() <= Date.now()

// remainingOf is what is left of a budget, never below zero.
const remainingOf = (spent: string, budget: string): string => {
  try {
    const left = BigInt(budget) - BigInt(spent)
    return (left > 0n ? left : 0n).toString()
  } catch {
    return budget
  }
}

// spentPercent stays in BigInt until the last step; atomic amounts overflow Number.
const spentPercent = (spent: string, budget: string): number => {
  try {
    return Math.min(100, Number((BigInt(spent) * 100n) / BigInt(budget)))
  } catch {
    return 0
  }
}

// formatPeriod reuses the form's preset names and falls back to raw seconds.
const formatPeriod = (seconds: number): string => {
  const preset = WINDOW_PRESETS.find((p) => p.seconds === seconds)
  if (preset) {
    return preset.label.toLowerCase()
  }
  if (seconds % 86400 === 0) {
    return `${seconds / 86400} days`
  }
  if (seconds % 3600 === 0) {
    return `${seconds / 3600} hours`
  }
  return `${seconds} seconds`
}

// The fields the rule form renders; errors on anything else are toasted.
const FORM_FIELDS: Array<keyof PaymentSpendRuleFormSchemaType> = [
  "name",
  "method",
  "maxAmountPerPayment",
  "windows",
  "network",
  "asset",
  "assetTransferMethod",
]

// AmountLabel shows an atomic amount in token units once the token resolves, else truncated atomic.
function AmountLabel({
  amount,
  network,
  asset,
  bare,
}: {
  amount: string
  network: string
  asset: string
  // bare drops the symbol, for a spent amount shown right before its budget.
  bare?: boolean
}) {
  const token = useTokenInfo(network, asset)
  if (isUnbounded(amount)) {
    return <Badge variant="destructive">unbounded</Badge>
  }
  if (token) {
    return (
      <span className="font-mono text-xs">
        {bare
          ? formatAtomicAmount(amount, token.decimals)
          : formatTokenAmount(amount, token)}
      </span>
    )
  }
  if (amount.length <= 12) {
    return (
      <span className="font-mono text-xs">{formatTokenAmount(amount)}</span>
    )
  }
  return (
    <HoverHint
      className="font-mono text-xs"
      content={formatTokenAmount(amount)}
    >
      {`${amount.slice(0, 12)}… units`}
    </HoverHint>
  )
}

export default function PaymentSpendPolicySection() {
  const { loading: identityLoading, isMinted } = useAgentIdentity()
  const canWrite = useAccess().can("payments", "write")
  const [policy, setPolicy] = React.useState<PaymentSpendPolicy | null>(null)
  const [rules, setRules] = React.useState<PaymentSpendRule[]>([])
  const [loading, setLoading] = React.useState(true)
  const [loadFailed, setLoadFailed] = React.useState(false)
  const [mutating, setMutating] = React.useState(false)

  // load reports whether it succeeded; on failure it already shows the retry state.
  const load = React.useCallback(async (): Promise<boolean> => {
    setLoading(true)
    setLoadFailed(false)
    try {
      // Sequential on purpose: both calls lazily materialize the policy server-side.
      const policyResponse = await getPaymentSpendPolicy()
      const rulesResponse = await listPaymentSpendRules()
      setPolicy(policyResponse.data)
      setRules(rulesResponse.rules)
      return true
    } catch (error) {
      setLoadFailed(true)
      setPolicy(null)
      // Pre-mint the runtime refuses the policy; the not-minted state already covers it.
      if (!isNotMintedError(error)) {
        toast.error(extractErrorMessage(error, "Failed to load spend policy"))
      }
      return false
    } finally {
      setLoading(false)
    }
  }, [])

  React.useEffect(() => {
    if (isMinted) void load()
  }, [load, isMinted])

  const reloadRules = async () => {
    const { rules } = await listPaymentSpendRules()
    setRules(rules)
  }

  const toRule = (
    values: PaymentSpendRuleFormSchemaType
  ): PaymentSpendRule => ({
    name: values.name,
    method: values.method,
    maxAmountPerPayment:
      values.maxAmountPerPayment.length === 0
        ? undefined
        : values.maxAmountPerPayment,
    windows: values.windows.map((window) => ({
      windowSeconds: Number(window.windowSeconds),
      maxAmount: window.maxAmount,
    })),
    network: values.network,
    asset: values.asset,
    assetTransferMethod:
      values.assetTransferMethod === ANY_TRANSFER_METHOD
        ? undefined
        : values.assetTransferMethod,
  })

  const onSaveRule =
    (existing?: PaymentSpendRule) =>
    async (
      values: PaymentSpendRuleFormSchemaType
    ): Promise<FormCompletionResult<PaymentSpendRuleFormField, "saved">> => {
      setMutating(true)
      try {
        const rule = toRule(values)
        if (existing?.id) {
          await updatePaymentSpendRule(existing.id, rule)
        } else {
          await createPaymentSpendRule(rule)
        }
        toast.success(existing ? "Spend rule updated" : "Spend rule added")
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
              message: "This token already has a rule — edit that one instead",
            },
          }
        }
        const validation = extractValidationError(error)
        if (validation) {
          const field = toFormField<PaymentSpendRuleFormField>(
            validation.field,
            FORM_FIELDS
          )
          if (field) {
            return { error: { field, message: validation.message } }
          }
          // A field with no form control: toast it rather than swallow it.
          toast.error(validation.message)
          return {}
        }
        toast.error(extractErrorMessage(error, "Failed to save the spend rule"))
        return {}
      } finally {
        setMutating(false)
      }
    }

  const onDeleteRule = async (rule: PaymentSpendRule) => {
    if (!rule.id) {
      return
    }
    setMutating(true)
    try {
      await deletePaymentSpendRule(rule.id)
    } catch (error) {
      toast.error(extractErrorMessage(error, "Failed to remove the spend rule"))
      setMutating(false)
      return
    }
    toast.success("Spend rule removed")
    // The rule is gone even if the refresh fails; reporting it as a removal failure invites a 404 on retry.
    try {
      await reloadRules()
    } catch (error) {
      toast.error(extractErrorMessage(error, "Failed to refresh the rules"))
    } finally {
      setMutating(false)
    }
  }

  // savePayees returns the runtime's refusal so the editor can keep the draft and show why.
  const savePayees = async (
    payToPatterns: string[]
  ): Promise<string | null> => {
    setMutating(true)
    try {
      const { data } = await updatePaymentSpendPolicy(payToPatterns)
      setPolicy(data)
      return null
    } catch (error) {
      return (
        extractValidationError(error)?.message ??
        extractErrorMessage(error, "Failed to save the payees")
      )
    } finally {
      setMutating(false)
    }
  }

  const onResetPolicy = async () => {
    setMutating(true)
    try {
      await deletePaymentSpendPolicy()
      toast.success("Spend policy reset")
      await load()
    } catch (error) {
      toast.error(
        extractErrorMessage(error, "Failed to reset the spend policy")
      )
    } finally {
      setMutating(false)
    }
  }

  // With no payee or no rule the agent cannot pay anything: matching is deny-by-default.
  const payees = policy?.payToPatterns ?? []
  const cannotSpend = rules.length === 0 || payees.length === 0
  const unrestricted =
    payees.includes(ANY_PATTERN) && rules.some(isUnrestricted)

  return (
    <Card className="lg:h-full lg:min-h-0 lg:overflow-hidden">
      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <div>
            <CardTitle>Spend policy</CardTitle>
            <CardDescription>
              What the agent may pay, and to whom.{" "}
              <DocsLink page="agent/payments" anchor="spending" />
            </CardDescription>
          </div>
          {policy ? (
            <Badge
              variant={
                unrestricted
                  ? "destructive"
                  : cannotSpend
                    ? "secondary"
                    : "default"
              }
            >
              {unrestricted
                ? "unrestricted"
                : cannotSpend
                  ? "cannot spend"
                  : "restricted"}
            </Badge>
          ) : null}
        </div>
      </CardHeader>
      <CardContent className="space-y-3 lg:flex lg:min-h-0 lg:flex-1 lg:flex-col">
        <SectionLoadState
          notMinted={!identityLoading && !isMinted}
          notMintedDescription="The spend policy is set once the agent's on-chain identity is minted."
          failed={loadFailed && !loading}
          failedTitle="Couldn't load the spend policy"
          onRetry={() => void load()}
          ready={!loading && policy !== null}
        >
          <>
            {unrestricted ? (
              <div className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm">
                <AlertTriangle className="mt-0.5 size-4 shrink-0 text-destructive dark:text-red-400" />
                <p className="text-muted-foreground">
                  Anyone can be paid any amount of a token. Narrow it first.
                </p>
              </div>
            ) : null}
            <div className="rounded-md border p-3">
              <PatternListEditor
                label="Payees"
                description="Addresses in any case, or regexes written in lowercase. A pattern must match the whole address."
                inputLabel="Payee address or regex"
                noun="payee"
                patterns={payees}
                onChange={savePayees}
                disabled={mutating}
                readOnly={!canWrite}
                allowAnyone
                anyoneWarning="The agent will be able to pay any address its rules allow."
                lastRemovalWarning="The agent won't be able to pay anyone until a payee is added again."
                empty={
                  <div className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/5 p-2 text-sm">
                    <AlertTriangle className="mt-0.5 size-4 shrink-0 text-destructive dark:text-red-400" />
                    <p className="text-muted-foreground">
                      Nobody can be paid yet.
                    </p>
                  </div>
                }
              />
            </div>
            {canWrite ? (
              <div className="flex items-center justify-end gap-2">
                <PaymentSpendRuleDialog onSave={onSaveRule()} />
              </div>
            ) : null}
            {rules.length === 0 ? (
              <EmptyState
                icon={Wallet}
                title="No spend rules"
                description="The agent cannot sign any payment until a rule allows one."
              />
            ) : (
              <div className="max-h-[28rem] overflow-y-auto lg:max-h-none lg:min-h-0 lg:flex-1">
                <Table>
                  <TableHeader className="sticky top-0 z-10 bg-card">
                    <TableRow>
                      <TableHead>Rule</TableHead>
                      <TableHead>Token</TableHead>
                      <TableHead>Cap per payment</TableHead>
                      <TableHead>Budget left</TableHead>
                      <TableHead className="w-20" />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {rules.map((rule) => (
                      <TableRow key={rule.id ?? rule.name}>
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
                              rule.assetTransferMethod ? (
                                <Badge variant="outline" className="text-xs">
                                  {rule.assetTransferMethod}
                                </Badge>
                              ) : null
                            }
                          />
                        </TableCell>
                        <TableCell>
                          {rule.maxAmountPerPayment === undefined ? (
                            <span className="text-xs text-muted-foreground">
                              none
                            </span>
                          ) : rule.maxAmountPerPayment === "0" ? (
                            <Badge variant="secondary">blocks</Badge>
                          ) : (
                            <AmountLabel
                              amount={rule.maxAmountPerPayment}
                              network={rule.network}
                              asset={rule.asset}
                            />
                          )}
                        </TableCell>
                        <TableCell>
                          {rule.windows.length === 0 ? (
                            <span className="text-xs text-muted-foreground">
                              no budget
                            </span>
                          ) : (
                            <div className="min-w-36 space-y-2">
                              {rule.windows.map((window) => (
                                <WindowUsage
                                  key={window.windowSeconds}
                                  window={window}
                                  network={rule.network}
                                  asset={rule.asset}
                                />
                              ))}
                            </div>
                          )}
                        </TableCell>
                        <TableCell>
                          {canWrite ? (
                            <div className="flex items-center justify-end gap-1">
                              <PaymentSpendRuleDialog
                                initialRule={rule}
                                onSave={onSaveRule(rule)}
                              />
                              <RemoveRuleButton
                                rule={rule}
                                disabled={mutating}
                                onConfirm={() => onDeleteRule(rule)}
                              />
                            </div>
                          ) : null}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </>
        </SectionLoadState>
      </CardContent>
      {canWrite && policy && isMinted ? (
        <CardFooter className="justify-end">
          <ConfirmDialog
            title="Reset the spend policy?"
            description="Every rule and payee is removed; the agent will not be able to pay anything until both are set again."
            confirmLabel="Reset"
            onConfirm={onResetPolicy}
          >
            <Button variant="destructive" size="sm" disabled={mutating}>
              <Trash2 />
              Reset policy
            </Button>
          </ConfirmDialog>
        </CardFooter>
      ) : null}
    </Card>
  )
}

// WindowUsage shows what is left of one budget and when its period rolls over.
function WindowUsage({
  window,
  network,
  asset,
}: {
  window: PaymentSpendRuleWindow
  network: string
  asset: string
}) {
  const lapsed = hasLapsed(window.resetsAt)
  const spent = lapsed ? "0" : (window.spent ?? "0")
  const blocked = window.maxAmount === "0"
  const unbounded = isUnbounded(window.maxAmount)
  const period = formatPeriod(window.windowSeconds)
  const percent = spentPercent(spent, window.maxAmount)
  return (
    <div className="space-y-1 text-xs">
      <div className="flex min-w-0 flex-wrap items-center gap-1">
        {blocked ? (
          <Badge variant="secondary">blocks</Badge>
        ) : unbounded ? (
          <AmountLabel
            amount={window.maxAmount}
            network={network}
            asset={asset}
          />
        ) : (
          <>
            <AmountLabel
              bare
              amount={remainingOf(spent, window.maxAmount)}
              network={network}
              asset={asset}
            />
            <span className="text-muted-foreground">of</span>
            <AmountLabel
              amount={window.maxAmount}
              network={network}
              asset={asset}
            />
            <span className="text-muted-foreground">left</span>
          </>
        )}
        <span className="text-muted-foreground">· {period}</span>
      </div>
      {blocked || unbounded ? null : (
        <div
          role="progressbar"
          aria-label={`Budget used this ${period}`}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          className="h-1 w-24 overflow-hidden rounded-full bg-muted"
        >
          <div className="h-full bg-primary" style={{ width: `${percent}%` }} />
        </div>
      )}
      {lapsed ? (
        <p className="text-muted-foreground">resets with the next payment</p>
      ) : window.resetsAt ? (
        <p className="text-muted-foreground">
          resets in {formatResetsIn(window.resetsAt)}
        </p>
      ) : null}
    </div>
  )
}

// RemoveRuleButton names the rule's token in its confirmation: the agent can no longer pay in it.
function RemoveRuleButton({
  rule,
  disabled,
  onConfirm,
}: {
  rule: PaymentSpendRule
  disabled: boolean
  onConfirm: () => void
}) {
  const symbol = useTokenInfo(rule.network, rule.asset)?.symbol
  const token = `${symbol ? `$${symbol}` : truncateEthAddress(rule.asset)} on ${formatNetwork(rule.network)}`
  return (
    <ConfirmDialog
      title={`Remove the spend rule for ${token}?`}
      description={`The agent will no longer be able to pay in ${token}.`}
      confirmLabel="Remove"
      onConfirm={onConfirm}
    >
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={`Remove spend rule ${rule.name}`}
        disabled={disabled}
      >
        <Trash2 />
      </Button>
    </ConfirmDialog>
  )
}
