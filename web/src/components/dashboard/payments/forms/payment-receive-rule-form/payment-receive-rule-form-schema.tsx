import type { FieldPath } from "react-hook-form"
import { z } from "zod"

import { getFacilitatorNetworks } from "@/configs/app-config"
import { ANY_PATTERN, isZeroAmount } from "@/lib/token-format"
import { isValidPattern } from "@/components/dashboard/payments/rule-form-errors"

const evmAddress = /^0x[0-9a-fA-F]{40}$/

// MAX_RULE_COLLECTIONS caps the distinct collections one rule reads on-chain.
export const MAX_RULE_COLLECTIONS = 50

export const PAYERS_ANYONE = "anyone"
export const PAYERS_SPECIFIC = "specific"

// canonicalUnits drops leading and trailing zeros so "1", "01" and "1.0" read as one price.
export const canonicalUnits = (amount: string): string => {
  const [whole, fraction = ""] = amount.trim().split(".")
  const trimmedWhole = whole.replace(/^0+(?=\d)/, "")
  const trimmedFraction = fraction.replace(/0+$/, "")
  return trimmedFraction.length > 0
    ? `${trimmedWhole}.${trimmedFraction}`
    : trimmedWhole
}

export const paymentReceiveRuleFormSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(1, "Name is required")
      .max(64, "Max 64 characters"),
    method: z.string().min(1),
    network: z
      .string()
      .regex(/^eip155:\d+$/, "Must be a CAIP-2 id, e.g. eip155:80002"),
    asset: z.string().regex(evmAddress, "Must be the token contract address"),
    payTo: z.string().regex(evmAddress, "Must be the receiving wallet address"),
    prices: z
      .array(
        z.object({
          // Converted to atomic units on submit.
          price: z
            .string()
            .trim()
            .regex(/^\d+(\.\d+)?$/, "A number, e.g. 0.01 (0 = free)"),
          payers: z.enum([PAYERS_ANYONE, PAYERS_SPECIFIC]),
          // Ignored for anyone: the row goes out as [ANY_PATTERN] with no collections.
          addressPatterns: z.array(
            z.string().refine(isValidPattern, "Not a valid regex")
          ),
          collections: z.array(
            z.object({
              network: z.string().regex(/^eip155:\d+$/),
              address: z
                .string()
                .regex(evmAddress, "Must be a collection contract address"),
            })
          ),
        })
      )
      .min(1, "Add at least one price"),
  })
  .superRefine((data, ctx) => {
    const seen = new Set<string>()
    const anyPaid = data.prices.some((row) => !isZeroAmount(row.price))
    let anyoneSeen = false
    data.prices.forEach((row, index) => {
      if (row.payers === PAYERS_SPECIFIC) {
        if (row.addressPatterns.includes(ANY_PATTERN)) {
          ctx.addIssue({
            code: "custom",
            message: '".*" matches everyone — choose Anyone instead',
            path: ["prices", index, "addressPatterns"],
          })
        } else if (
          row.addressPatterns.length === 0 &&
          row.collections.length === 0
        ) {
          ctx.addIssue({
            code: "custom",
            message: "Add at least one wallet or collection",
            path: ["prices", index, "addressPatterns"],
          })
        }
      } else {
        if (anyoneSeen) {
          ctx.addIssue({
            code: "custom",
            message: "Only one price can be for anyone",
            path: ["prices", index, "addressPatterns"],
          })
        }
        anyoneSeen = true
        if (anyPaid && isZeroAmount(row.price)) {
          ctx.addIssue({
            code: "custom",
            message:
              "A free price for anyone leaves no caller to pay the other prices",
            path: ["prices", index, "price"],
          })
        }
      }
      const price = canonicalUnits(row.price)
      if (seen.has(price)) {
        ctx.addIssue({
          code: "custom",
          message: "This price already has a row — add its callers there",
          path: ["prices", index, "price"],
        })
      }
      seen.add(price)
    })
    const collections = new Set(
      data.prices
        .filter((row) => row.payers === PAYERS_SPECIFIC)
        .flatMap((row) =>
          row.collections.map(
            (collection) =>
              `${collection.network}:${collection.address.toLowerCase()}`
          )
        )
    )
    if (collections.size > MAX_RULE_COLLECTIONS) {
      ctx.addIssue({
        code: "custom",
        message: `At most ${MAX_RULE_COLLECTIONS} distinct collections per rule`,
        path: ["prices"],
      })
    }
    // Only paid prices need a facilitator network.
    if (anyPaid && !getFacilitatorNetworks().includes(data.network)) {
      ctx.addIssue({
        code: "custom",
        message:
          "No payment facilitator is available for this network — only free prices can use it",
        path: ["network"],
      })
    }
  })

export type PaymentReceiveRuleFormSchemaType = z.infer<
  typeof paymentReceiveRuleFormSchema
>

// PaymentReceiveRuleFormField names any form control, including one price row's field.
export type PaymentReceiveRuleFormField =
  FieldPath<PaymentReceiveRuleFormSchemaType>
