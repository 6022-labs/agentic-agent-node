import React from "react"
import { useFieldArray, useForm, useWatch } from "react-hook-form"
import { Info, Plus, Trash2 } from "lucide-react"
import { zodResolver } from "@hookform/resolvers/zod"

import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  WINDOW_PRESETS,
  X402_METHOD,
  type PaymentSpendRule,
  type PaymentSpendRuleWindow,
} from "@/models/payment-spend-policy"
import type { FormCompletionResult } from "@/models/api/validation-error"
import type { Erc20Info } from "@/lib/erc20"
import { getAppConfig } from "@/configs/app-config"
import {
  default6022Token,
  formatAtomicAmount,
  isZeroAmount,
} from "@/lib/token-format"
import HoverHint from "@/components/dashboard/payments/hover-hint"
import TokenAmountInput from "@/components/dashboard/payments/token-amount-input"
import TokenContractField from "@/components/dashboard/payments/token-contract-field"
import { useTokenAmountUnits } from "@/components/dashboard/payments/use-token-amount-units"
import {
  ANY_TRANSFER_METHOD,
  CUSTOM_PERIOD,
  MAX_WINDOWS,
  PERIOD_UNITS,
  paymentSpendRuleFormSchema,
  windowSecondsOf,
  type PaymentSpendRuleFormField,
  type PaymentSpendRuleFormSchemaType,
  type PaymentSpendRuleFormWindow,
  type PeriodUnit,
} from "./payment-spend-rule-form-schema"

type Props = {
  // When set, the form edits this rule instead of creating one.
  initialRule?: PaymentSpendRule
  onFormComplete: (
    values: PaymentSpendRuleFormSchemaType
  ) => Promise<FormCompletionResult<PaymentSpendRuleFormField>>
}

const ZERO_HINT = "0 blocks this token"

const CUSTOM_UNITS: PeriodUnit[] = ["minutes", "hours", "days"]

const presetWindow = (seconds: number): PaymentSpendRuleFormWindow => ({
  windowSeconds: String(seconds),
  customCount: "",
  customUnit: "days",
  maxAmount: "",
})

// toFormWindow shows a stored period as a preset, else in the largest unit that divides it.
const toFormWindow = (
  window: PaymentSpendRuleWindow
): PaymentSpendRuleFormWindow => {
  const seconds = window.windowSeconds
  if (WINDOW_PRESETS.some((preset) => preset.seconds === seconds)) {
    return { ...presetWindow(seconds), maxAmount: window.maxAmount }
  }
  const unit =
    (["days", "hours", "minutes"] as const).find(
      (candidate) => seconds % PERIOD_UNITS[candidate] === 0
    ) ?? "seconds"
  return {
    windowSeconds: CUSTOM_PERIOD,
    customCount: String(seconds / PERIOD_UNITS[unit]),
    customUnit: unit,
    maxAmount: window.maxAmount,
  }
}

export default function PaymentSpendRuleForm({
  initialRule,
  onFormComplete,
}: Props) {
  // Reachable chains as CAIP-2 networks; the edited rule's network is always kept.
  const networkOptions = React.useMemo(() => {
    const ids = new Set(
      Object.keys(getAppConfig().evmChains).map((id) => `eip155:${id}`)
    )
    if (initialRule?.network) ids.add(initialRule.network)
    return [...ids]
  }, [initialRule])

  const form = useForm<PaymentSpendRuleFormSchemaType>({
    resolver: zodResolver(paymentSpendRuleFormSchema),
    defaultValues: initialRule
      ? {
          name: initialRule.name,
          method: initialRule.method || X402_METHOD,
          // Atomic until useTokenAmountUnits converts them with the stored token's decimals.
          maxAmountPerPayment: initialRule.maxAmountPerPayment ?? "",
          windows: initialRule.windows.map(toFormWindow),
          network: initialRule.network,
          asset: initialRule.asset,
          assetTransferMethod: (initialRule.assetTransferMethod ||
            ANY_TRANSFER_METHOD) as PaymentSpendRuleFormSchemaType["assetTransferMethod"],
        }
      : {
          name: "",
          method: X402_METHOD,
          maxAmountPerPayment: "",
          windows: [presetWindow(86400)],
          network: networkOptions[0] ?? "",
          asset: default6022Token(networkOptions[0] ?? ""),
          assetTransferMethod: ANY_TRANSFER_METHOD,
        },
  })

  const windowRows = useFieldArray({ control: form.control, name: "windows" })
  const cap = useWatch({ control: form.control, name: "maxAmountPerPayment" })
  const windows = useWatch({ control: form.control, name: "windows" })
  const network = useWatch({ control: form.control, name: "network" })
  const asset = useWatch({ control: form.control, name: "asset" })

  const stored = React.useMemo(
    () =>
      initialRule
        ? { network: initialRule.network, asset: initialRule.asset }
        : undefined,
    [initialRule]
  )
  const onStoredUnits = React.useCallback(
    (info: Erc20Info | null) => {
      if (!info || !initialRule) return
      // A value already changed (or a row removed) keeps what is there now.
      const convert = (field: PaymentSpendRuleFormField, atomic: string) => {
        if (form.getValues(field) === atomic) {
          form.setValue(field, formatAtomicAmount(atomic, info.decimals))
        }
      }
      const storedCap = initialRule.maxAmountPerPayment
      if (storedCap !== undefined) convert("maxAmountPerPayment", storedCap)
      initialRule.windows.forEach((window, index) =>
        convert(`windows.${index}.maxAmount`, window.maxAmount)
      )
    },
    [initialRule, form]
  )
  const units = useTokenAmountUnits({
    token: { network, asset },
    stored,
    amountsEmpty:
      (cap ?? "").trim().length === 0 &&
      (windows ?? []).every(
        (window) => (window?.maxAmount ?? "").trim().length === 0
      ),
    onStoredUnits,
  })

  const keystrokeError =
    (field: PaymentSpendRuleFormField) => (message: string | null) =>
      message
        ? form.setError(field, { type: "manual", message })
        : form.clearErrors(field)

  // The next preset not used yet, so "Add budget" rarely needs a second click.
  const addWindow = () => {
    const used = new Set(form.getValues("windows").map(windowSecondsOf))
    const next = WINDOW_PRESETS.find((preset) => !used.has(preset.seconds))
    windowRows.append(
      next
        ? presetWindow(next.seconds)
        : {
            windowSeconds: CUSTOM_PERIOD,
            customCount: "",
            customUnit: "days",
            maxAmount: "",
          }
    )
  }

  // No reset: success unmounts the form, failure keeps values for a retry. Amounts go out in atomic units.
  const onSubmit = async (values: PaymentSpendRuleFormSchemaType) => {
    if (!units.ready) return
    let atomicCap = ""
    if (values.maxAmountPerPayment.length > 0) {
      const converted = units.toAtomic(values.maxAmountPerPayment)
      if ("error" in converted) {
        form.setError("maxAmountPerPayment", {
          type: "manual",
          message: converted.error,
        })
        return
      }
      atomicCap = converted.atomic
    }
    const atomicWindows: string[] = []
    for (const [index, window] of values.windows.entries()) {
      const converted = units.toAtomic(window.maxAmount)
      if ("error" in converted) {
        form.setError(`windows.${index}.maxAmount`, {
          type: "manual",
          message: converted.error,
        })
        return
      }
      atomicWindows.push(converted.atomic)
    }
    if (
      atomicCap.length > 0 &&
      atomicWindows.some((max) => BigInt(atomicCap) > BigInt(max))
    ) {
      form.setError("maxAmountPerPayment", {
        type: "manual",
        message: "Cannot exceed any budget",
      })
      return
    }

    const { error } = await onFormComplete({
      ...values,
      maxAmountPerPayment: atomicCap,
      windows: values.windows.map((window, index) => ({
        ...window,
        windowSeconds: String(windowSecondsOf(window)),
        maxAmount: atomicWindows[index],
      })),
    })
    if (error) {
      form.setError(error.field, { type: "server", message: error.message })
    }
  }

  const windowsError =
    form.formState.errors.windows?.root?.message ??
    form.formState.errors.windows?.message

  return (
    <Form {...form}>
      <form
        id="payment-spend-rule-form"
        onSubmit={(event) => void form.handleSubmit(onSubmit)(event)}
        className="space-y-4"
      >
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input placeholder="Only Base, small amounts" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <TokenContractField
          networkOptions={networkOptions}
          lookup={units.lookup}
        />
        <div className="grid items-start gap-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
          <FormField
            control={form.control}
            name="assetTransferMethod"
            render={({ field }) => (
              <FormItem>
                <FormLabel>
                  Transfer method
                  <HoverHint content="EIP-3009 moves the token with a one-off signature. Permit2 first needs a standing allowance from the agent wallet to the Permit2 contract.">
                    <Info className="size-3.5 text-muted-foreground" />
                  </HoverHint>
                </FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value={ANY_TRANSFER_METHOD}>
                      Any (EIP-3009, Permit2, EIP-2612)
                    </SelectItem>
                    <SelectItem value="eip3009">EIP-3009 only</SelectItem>
                    <SelectItem value="permit2">Permit2 only</SelectItem>
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="maxAmountPerPayment"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Cap per payment{units.unitsLabel}</FormLabel>
                <FormControl>
                  <TokenAmountInput
                    placeholder="Optional"
                    units={units}
                    {...field}
                    onKeystrokeError={keystrokeError(field.name)}
                  />
                </FormControl>
                <FormDescription>
                  {units.hint(cap) ??
                    (cap.trim().length === 0 ? "Empty = no cap." : ZERO_HINT)}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
        <div className="space-y-2">
          <p className="text-sm font-medium">Budgets{units.unitsLabel}</p>
          {windowRows.fields.map((row, index) => {
            const window = windows[index]
            const custom = window?.windowSeconds === CUSTOM_PERIOD
            return (
              <div
                key={row.id}
                className="flex items-start gap-2 rounded-md border p-3"
              >
                <div className="w-56 shrink-0 space-y-2">
                  <FormField
                    control={form.control}
                    name={`windows.${index}.windowSeconds`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>Period</FormLabel>
                        <Select
                          value={field.value}
                          onValueChange={field.onChange}
                        >
                          <FormControl>
                            <SelectTrigger className="w-full">
                              <SelectValue />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {WINDOW_PRESETS.map((preset) => (
                              <SelectItem
                                key={preset.seconds}
                                value={String(preset.seconds)}
                              >
                                {preset.label}
                              </SelectItem>
                            ))}
                            <SelectItem value={CUSTOM_PERIOD}>
                              Custom
                            </SelectItem>
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  {custom ? (
                    <div className="flex items-start gap-2">
                      <FormField
                        control={form.control}
                        name={`windows.${index}.customCount`}
                        render={({ field }) => (
                          <FormItem className="flex-1">
                            <FormControl>
                              <Input
                                aria-label="Period length"
                                placeholder="2"
                                inputMode="numeric"
                                {...field}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                      <FormField
                        control={form.control}
                        name={`windows.${index}.customUnit`}
                        render={({ field }) => (
                          <FormItem className="w-28">
                            <Select
                              value={field.value}
                              onValueChange={field.onChange}
                            >
                              <FormControl>
                                <SelectTrigger
                                  className="w-full"
                                  aria-label="Period unit"
                                >
                                  <SelectValue />
                                </SelectTrigger>
                              </FormControl>
                              <SelectContent>
                                {(field.value === "seconds"
                                  ? (["seconds", ...CUSTOM_UNITS] as const)
                                  : CUSTOM_UNITS
                                ).map((unit) => (
                                  <SelectItem key={unit} value={unit}>
                                    {unit}
                                  </SelectItem>
                                ))}
                              </SelectContent>
                            </Select>
                          </FormItem>
                        )}
                      />
                    </div>
                  ) : null}
                </div>
                <FormField
                  control={form.control}
                  name={`windows.${index}.maxAmount`}
                  render={({ field }) => (
                    <FormItem className="flex-1">
                      <FormLabel>Budget</FormLabel>
                      <FormControl>
                        <TokenAmountInput
                          placeholder="Amount"
                          units={units}
                          {...field}
                          onKeystrokeError={keystrokeError(field.name)}
                        />
                      </FormControl>
                      <FormDescription>
                        {units.hint(field.value) ??
                          (isZeroAmount(field.value) ? ZERO_HINT : undefined)}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="mt-7"
                  aria-label="Remove budget"
                  onClick={() => windowRows.remove(index)}
                >
                  <Trash2 />
                </Button>
              </div>
            )
          })}
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={windowRows.fields.length >= MAX_WINDOWS}
            onClick={addWindow}
          >
            <Plus />
            Add budget
          </Button>
          {windowsError ? (
            <p className="text-sm text-destructive dark:text-red-400">
              {windowsError}
            </p>
          ) : null}
        </div>
      </form>
    </Form>
  )
}
