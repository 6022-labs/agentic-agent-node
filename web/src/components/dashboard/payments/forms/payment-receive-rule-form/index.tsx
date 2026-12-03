import React from "react"
import { useFieldArray, useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { Plus, Trash2, X } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { DocsLink } from "@/components/dashboard/docs-link"
import { Button } from "@/components/ui/button"
import {
  Form,
  FormControl,
  FormDescription,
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
import {
  X402_METHOD,
  type PaymentReceiveRule,
  type PaymentReceiveRulePrice,
  type PaymentReceiveRulePriceCollection,
} from "@/models/payment-receive-policy"
import { getAppConfig, getFacilitatorNetworks } from "@/configs/app-config"
import type { FormCompletionResult } from "@/models/api/validation-error"
import type { Erc20Info } from "@/lib/erc20"
import { truncateEthAddress } from "@/lib/utils"
import {
  ANY_PATTERN,
  default6022Token,
  formatAtomicAmount,
  formatNetwork,
  isZeroAmount,
} from "@/lib/token-format"
import { firstErrorMessage } from "@/components/dashboard/payments/rule-form-errors"
import PatternListEditor from "@/components/dashboard/payments/pattern-list-editor"
import TokenAmountInput from "@/components/dashboard/payments/token-amount-input"
import TokenContractField from "@/components/dashboard/payments/token-contract-field"
import {
  useTokenAmountUnits,
  type TokenAmountUnits,
} from "@/components/dashboard/payments/use-token-amount-units"
import { useAgentCollections } from "@/components/dashboard/identity/use-agent-collections"
import {
  PAYERS_ANYONE,
  PAYERS_SPECIFIC,
  canonicalUnits,
  paymentReceiveRuleFormSchema,
  type PaymentReceiveRuleFormField,
  type PaymentReceiveRuleFormSchemaType,
} from "./payment-receive-rule-form-schema"

type Props = {
  // Pre-fills new rules as paying to the agent's own wallet.
  agentWalletAddress: string
  // When set, the form edits this rule instead of creating one.
  initialRule?: PaymentReceiveRule
  onFormComplete: (
    values: PaymentReceiveRuleFormSchemaType
  ) => Promise<FormCompletionResult<PaymentReceiveRuleFormField>>
}

type PriceRow = PaymentReceiveRuleFormSchemaType["prices"][number]

const NEW_ROW: PriceRow = {
  price: "",
  payers: PAYERS_ANYONE,
  addressPatterns: [],
  collections: [],
}

// toRow reads a stored price as anyone only when it is exactly [ANY_PATTERN] with no collections.
const toRow = (price: PaymentReceiveRulePrice): PriceRow => {
  const anyone =
    price.addressPatterns.length === 1 &&
    price.addressPatterns[0] === ANY_PATTERN &&
    price.collections.length === 0
  return {
    price: price.price,
    payers: anyone ? PAYERS_ANYONE : PAYERS_SPECIFIC,
    addressPatterns: anyone ? [] : price.addressPatterns,
    collections: price.collections,
  }
}

const plural = (count: number, noun: string): string =>
  `${count} ${noun}${count === 1 ? "" : "s"}`

export default function PaymentReceiveRuleForm({
  agentWalletAddress,
  initialRule,
  onFormComplete,
}: Props) {
  const facilitatorNetworks = getFacilitatorNetworks()
  // Reachable chains as CAIP-2 networks (the x402 rule shape): free rules may
  // target any reachable chain, paid rules only facilitator networks.
  const reachableNetworks = React.useMemo(
    () => Object.keys(getAppConfig().evmChains).map((id) => `eip155:${id}`),
    []
  )
  const defaultNewRuleNetwork =
    facilitatorNetworks[0] ?? reachableNetworks[0] ?? ""

  const form = useForm<PaymentReceiveRuleFormSchemaType>({
    resolver: zodResolver(paymentReceiveRuleFormSchema),
    defaultValues: initialRule
      ? {
          name: initialRule.name,
          method: initialRule.method || X402_METHOD,
          network: initialRule.network,
          asset: initialRule.asset,
          payTo: initialRule.payTo,
          // Atomic until useTokenAmountUnits converts them with the stored token's decimals.
          prices: initialRule.prices.map(toRow),
        }
      : {
          name: "",
          method: X402_METHOD,
          network: defaultNewRuleNetwork,
          asset: default6022Token(defaultNewRuleNetwork),
          payTo: agentWalletAddress,
          prices: [{ ...NEW_ROW, price: "0.01" }],
        },
  })

  // A stored rule the backend now refuses shows why as soon as it opens.
  React.useEffect(() => {
    if (initialRule) void form.trigger("prices")
  }, [initialRule, form])

  const priceRows = useFieldArray({ control: form.control, name: "prices" })
  const prices = useWatch({ control: form.control, name: "prices" })
  const network = useWatch({ control: form.control, name: "network" })
  const asset = useWatch({ control: form.control, name: "asset" })
  const allFree = prices.every((row) => isZeroAmount(row.price))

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
      initialRule.prices.forEach((row, index) => {
        const field = `prices.${index}.price` as const
        if (row.price !== "0" && form.getValues(field) === row.price) {
          form.setValue(field, formatAtomicAmount(row.price, info.decimals))
        }
      })
    },
    [initialRule, form]
  )
  const units = useTokenAmountUnits({
    token: { network, asset },
    stored,
    amountsEmpty: prices.every((row) => row.price.trim().length === 0),
    onStoredUnits,
  })

  // Paid prices need a facilitator network; all-free rules may use any reachable chain; the edited one is kept.
  const networkOptions = React.useMemo(() => {
    const ids = new Set<string>(facilitatorNetworks)
    if (allFree) reachableNetworks.forEach((n) => ids.add(n))
    if (initialRule) ids.add(initialRule.network)
    return [...ids]
  }, [allFree, initialRule, facilitatorNetworks, reachableNetworks])

  // Cross-row rules live in superRefine, so one row's change can clear or raise another's error.
  const revalidatePrices = () => {
    if (form.formState.isSubmitted || form.formState.errors.prices) {
      void form.trigger("prices")
    }
  }

  // No reset: success unmounts the form, failure keeps values for a retry. Prices go out in atomic units.
  const onSubmit = async (values: PaymentReceiveRuleFormSchemaType) => {
    if (!units.ready) return
    const atomicPrices: string[] = []
    for (const [index, row] of values.prices.entries()) {
      const converted = units.toAtomic(row.price)
      if ("error" in converted) {
        form.setError(`prices.${index}.price`, {
          type: "manual",
          message: converted.error,
        })
        return
      }
      atomicPrices.push(converted.atomic)
    }

    const { error } = await onFormComplete({
      ...values,
      prices: values.prices.map((row, index) =>
        row.payers === PAYERS_ANYONE
          ? {
              price: atomicPrices[index],
              payers: row.payers,
              addressPatterns: [ANY_PATTERN],
              collections: [],
            }
          : {
              price: atomicPrices[index],
              payers: row.payers,
              addressPatterns: row.addressPatterns,
              collections: row.collections.map((collection) => ({
                network: collection.network,
                address: collection.address.toLowerCase(),
              })),
            }
      ),
    })

    if (error) {
      form.setError(error.field, { type: "server", message: error.message })
    }
  }

  const pricesError =
    form.formState.errors.prices?.root?.message ??
    form.formState.errors.prices?.message

  // A row's payer error may sit on its patterns or its collections, on the list or on one entry.
  const payersError = (index: number): string | undefined =>
    firstErrorMessage(form.formState.errors.prices?.[index]?.addressPatterns) ??
    firstErrorMessage(form.formState.errors.prices?.[index]?.collections)

  return (
    <Form {...form}>
      <form
        id="payment-receive-rule-form"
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
                <Input placeholder="Public price" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <TokenContractField
          networkOptions={networkOptions}
          lookup={units.lookup}
        />
        <FormField
          control={form.control}
          name="payTo"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Receiving wallet</FormLabel>
              <FormControl>
                <Input placeholder="0x…" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <div className="space-y-2">
          <FormLabel>Prices per call{units.unitsLabel}</FormLabel>
          {priceRows.fields.map((row, index) => {
            const values = prices[index]
            const free = isZeroAmount(values?.price ?? "")
            const specific = values?.payers === PAYERS_SPECIFIC
            return (
              <div key={row.id} className="space-y-3 rounded-md border p-3">
                <div className="flex items-start gap-2">
                  <FormField
                    control={form.control}
                    name={`prices.${index}.price`}
                    render={({ field }) => (
                      <FormItem className="flex-1">
                        <FormLabel>Price</FormLabel>
                        <div className="flex items-center gap-3">
                          <FormControl>
                            <TokenAmountInput
                              className="w-44"
                              placeholder="0.01"
                              aria-label="Price per call"
                              units={units}
                              {...field}
                              onKeystrokeError={(message) =>
                                message
                                  ? form.setError(field.name, {
                                      type: "manual",
                                      message,
                                    })
                                  : form.clearErrors(field.name)
                              }
                            />
                          </FormControl>
                          <FormDescription>
                            {units.hint(field.value) ??
                              (free ? "Free." : undefined)}
                          </FormDescription>
                        </div>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="mt-7"
                    aria-label="Remove price"
                    disabled={priceRows.fields.length === 1}
                    onClick={() => {
                      priceRows.remove(index)
                      revalidatePrices()
                    }}
                  >
                    <Trash2 />
                  </Button>
                </div>
                <FormField
                  control={form.control}
                  name={`prices.${index}.payers`}
                  render={({ field }) => (
                    <FormItem>
                      <fieldset className="space-y-2">
                        <legend className="text-sm font-medium">
                          {free ? "Who gets this price" : "Who pays"}
                        </legend>
                        <div className="flex flex-wrap gap-x-4 gap-y-1">
                          {(
                            [
                              [PAYERS_ANYONE, "Anyone"],
                              [
                                PAYERS_SPECIFIC,
                                "Specific wallets & collections",
                              ],
                            ] as const
                          ).map(([value, label]) => (
                            <label
                              key={value}
                              className="flex items-center gap-2 text-sm"
                            >
                              <input
                                type="radio"
                                className="accent-primary"
                                name={field.name}
                                value={value}
                                checked={field.value === value}
                                onChange={() => {
                                  field.onChange(value)
                                  revalidatePrices()
                                }}
                                onBlur={field.onBlur}
                              />
                              {label}
                            </label>
                          ))}
                        </div>
                      </fieldset>
                    </FormItem>
                  )}
                />
                {specific ? (
                  <>
                    <FormField
                      control={form.control}
                      name={`prices.${index}.addressPatterns`}
                      render={({ field }) => (
                        <PatternListEditor
                          label="Wallets"
                          description="Addresses, or regexes that match the whole lowercase address."
                          inputLabel="Payer address or regex"
                          noun="wallet"
                          patterns={field.value}
                          onChange={(next) => {
                            field.onChange(next)
                            revalidatePrices()
                          }}
                        />
                      )}
                    />
                    <FormField
                      control={form.control}
                      name={`prices.${index}.collections`}
                      render={({ field }) => (
                        <CollectionsEditor
                          collections={field.value}
                          networks={reachableNetworks}
                          ruleNetwork={network}
                          onChange={(next) => {
                            field.onChange(next)
                            revalidatePrices()
                          }}
                        />
                      )}
                    />
                  </>
                ) : null}
                {payersError(index) ? (
                  <p className="text-sm text-destructive dark:text-red-400">
                    {payersError(index)}
                  </p>
                ) : null}
                <PriceSummary row={values} units={units} />
              </div>
            )
          })}
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => {
              priceRows.append({ ...NEW_ROW })
              revalidatePrices()
            }}
          >
            <Plus />
            Add price
          </Button>
          {pricesError ? (
            <p className="text-sm text-destructive dark:text-red-400">
              {pricesError}
            </p>
          ) : null}
        </div>
      </form>
    </Form>
  )
}

// PriceSummary reads one price row back as a sentence, e.g. "Anyone pays 0.01 $6022 per call · advertised to callers".
function PriceSummary({
  row,
  units,
}: {
  row: PriceRow | undefined
  units: TokenAmountUnits
}) {
  if (!row) return null
  const price = row.price.trim()
  if (!/^\d+(\.\d+)?$/.test(price)) return null
  const anyone = row.payers === PAYERS_ANYONE
  const wallets = row.addressPatterns.length
  const collections = row.collections.length
  const parts = anyone
    ? ["Anyone"]
    : [
        wallets > 0 ? plural(wallets, "wallet") : null,
        collections > 0 ? plural(collections, "collection") : null,
      ].filter((part): part is string => part !== null)
  if (parts.length === 0) return null
  const singular = anyone || wallets + collections === 1
  const free = isZeroAmount(price)
  const amount =
    units.mode === "token" && units.info
      ? `${canonicalUnits(price)} $${units.info.symbol}`
      : `${price} atomic units`
  const action = free
    ? singular
      ? "gets in free"
      : "get in free"
    : `${singular ? "pays" : "pay"} ${amount} per call`
  const reach = anyone
    ? free
      ? ""
      : " · advertised to callers"
    : " · not advertised"
  return (
    <p className="text-xs text-muted-foreground">
      {parts.join(" + ")} {action}
      {reach}
    </p>
  )
}

// CollectionsEditor edits the collections one price is open to.
function CollectionsEditor({
  collections,
  networks,
  ruleNetwork,
  onChange,
}: {
  collections: PaymentReceiveRulePriceCollection[]
  networks: string[]
  ruleNetwork: string
  onChange: (collections: PaymentReceiveRulePriceCollection[]) => void
}) {
  const pickNetwork = (preferred: string) =>
    networks.includes(preferred) ? preferred : (networks[0] ?? "")
  const [network, setNetwork] = React.useState(() => pickNetwork(ruleNetwork))
  // The picker follows the rule's network until the operator picks another.
  const [followedNetwork, setFollowedNetwork] = React.useState(ruleNetwork)
  if (followedNetwork !== ruleNetwork) {
    setFollowedNetwork(ruleNetwork)
    setNetwork(pickNetwork(ruleNetwork))
  }
  const [draft, setDraft] = React.useState("")
  const [draftError, setDraftError] = React.useState<string | null>(null)
  const { collections: known } = useAgentCollections(
    network.replace("eip155:", "")
  )

  const add = (address: string) => {
    const lowered = address.trim().toLowerCase()
    if (!/^0x[0-9a-f]{40}$/.test(lowered)) {
      setDraftError("Must be a collection contract address (0x + 40 hex)")
      return
    }
    setDraftError(null)
    const taken = collections.some(
      (collection) =>
        collection.network === network && collection.address === lowered
    )
    if (!taken) onChange([...collections, { network, address: lowered }])
    setDraft("")
  }

  const listedOf = (collection: PaymentReceiveRulePriceCollection) =>
    collection.network === network
      ? known?.find(
          (candidate) => candidate.address.toLowerCase() === collection.address
        )
      : undefined
  const nameOf = (collection: PaymentReceiveRulePriceCollection) =>
    listedOf(collection)?.name
  // Only listed collections expose their moderator count.
  const hasOpen = collections.some(
    (collection) => listedOf(collection)?.moderatorCount === 0
  )

  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">Agents of collections</p>
      <p className="text-xs text-muted-foreground">
        Every agent in these collections, even future ones; prefer moderated
        collections.{" "}
        <DocsLink page="agent/payments" anchor="agents-of-a-collection" />
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <Select value={network} onValueChange={setNetwork}>
          <SelectTrigger className="w-40" aria-label="Collection network">
            <SelectValue placeholder="Network" />
          </SelectTrigger>
          <SelectContent>
            {networks.map((option) => (
              <SelectItem key={option} value={option}>
                {formatNetwork(option)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {known && known.length > 0 ? (
          <Select value="" onValueChange={add}>
            <SelectTrigger className="min-w-40 flex-1" aria-label="Collection">
              <SelectValue placeholder="Pick a collection" />
            </SelectTrigger>
            <SelectContent>
              {known.map((collection) => (
                <SelectItem key={collection.address} value={collection.address}>
                  {collection.name}
                  {collection.moderatorCount === 0 ? " (open)" : ""}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : null}
      </div>
      <div className="flex items-center gap-2">
        <Input
          className="font-mono text-xs"
          aria-label="Collection address"
          placeholder="0x… collection contract"
          value={draft}
          onChange={(event) => {
            setDraft(event.target.value)
            setDraftError(null)
          }}
          onKeyDown={(event) => {
            if (event.key === "Enter") {
              event.preventDefault()
              add(draft)
            }
          }}
        />
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={draft.trim().length === 0}
          onClick={() => add(draft)}
        >
          <Plus />
          Add
        </Button>
      </div>
      {hasOpen ? (
        <p className="text-sm text-amber-600 dark:text-amber-400">
          An open collection is picked: anyone can mint an agent into it and get
          this price.
        </p>
      ) : null}
      {draftError ? (
        <p className="text-sm text-destructive dark:text-red-400">
          {draftError}
        </p>
      ) : null}
      {collections.length > 0 ? (
        <div className="flex max-h-24 flex-wrap items-center gap-1 overflow-y-auto">
          {collections.map((collection, index) => (
            <Badge
              key={`${collection.network}:${collection.address}`}
              variant="outline"
              className="gap-1 font-mono text-xs"
              title={`${collection.network} ${collection.address}`}
            >
              {nameOf(collection) ?? truncateEthAddress(collection.address)}
              <span className="text-muted-foreground">
                {formatNetwork(collection.network)}
              </span>
              <button
                type="button"
                aria-label={`Remove ${collection.address}`}
                onClick={() =>
                  onChange(collections.filter((_, other) => other !== index))
                }
              >
                <X className="size-3" />
              </button>
            </Badge>
          ))}
        </div>
      ) : null}
    </div>
  )
}
