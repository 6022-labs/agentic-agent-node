import type { FieldPath } from "react-hook-form"
import { z } from "zod"

// ANY_TRANSFER_METHOD is the select's stand-in for "any"; the wire omits the field.
export const ANY_TRANSFER_METHOD = "any"

// CUSTOM_PERIOD is the period select's value for a period no preset names.
export const CUSTOM_PERIOD = "custom"

// PERIOD_UNITS are a custom period's units, in seconds; "seconds" only shows for a stored period no other unit fits.
export const PERIOD_UNITS = {
  seconds: 1,
  minutes: 60,
  hours: 3600,
  days: 86400,
} as const

export type PeriodUnit = keyof typeof PERIOD_UNITS

// MAX_WINDOW_SECONDS mirrors the runtime's 10-year cap on a period.
const MAX_WINDOW_SECONDS = 315360000

// MAX_WINDOWS mirrors the runtime's MaxPaymentSpendRuleWindows.
export const MAX_WINDOWS = 10

// MAX_NAME_BYTES mirrors the runtime, which counts UTF-8 bytes, not characters.
const MAX_NAME_BYTES = 64

const amount = z
  .string()
  .trim()
  .regex(/^\d+(\.\d+)?$/, "A number, e.g. 10 (0 blocks this token)")

const windowSchema = z.object({
  // A preset's seconds, or CUSTOM_PERIOD to read customCount × customUnit.
  windowSeconds: z.string(),
  customCount: z.string().trim(),
  customUnit: z.enum(["seconds", "minutes", "hours", "days"]),
  maxAmount: amount,
})

export type PaymentSpendRuleFormWindow = z.infer<typeof windowSchema>

// windowSecondsOf is a budget row's period in seconds, or null when its custom period is not a whole number.
export const windowSecondsOf = (
  window: PaymentSpendRuleFormWindow
): number | null => {
  if (window.windowSeconds !== CUSTOM_PERIOD) {
    return Number(window.windowSeconds)
  }
  if (!/^[1-9]\d*$/.test(window.customCount)) return null
  return Number(window.customCount) * PERIOD_UNITS[window.customUnit]
}

export const paymentSpendRuleFormSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(1, "Name is required")
      .refine(
        (value) => new TextEncoder().encode(value).length <= MAX_NAME_BYTES,
        `Max ${MAX_NAME_BYTES} bytes (accents and emoji count as several)`
      ),
    method: z.string().min(1),
    // Empty leaves payments bounded by the budgets only.
    maxAmountPerPayment: z
      .string()
      .trim()
      .regex(/^(\d+(\.\d+)?)?$/, "A number, e.g. 0.5 (empty = no cap)"),
    windows: z
      .array(windowSchema)
      .max(MAX_WINDOWS, `At most ${MAX_WINDOWS} budgets`),
    network: z
      .string()
      .trim()
      .regex(/^eip155:\d+$/, "Pick a network"),
    asset: z
      .string()
      .trim()
      .regex(/^0x[0-9a-fA-F]{40}$/, "A 0x-prefixed token contract address"),
    assetTransferMethod: z.enum([ANY_TRANSFER_METHOD, "eip3009", "permit2"]),
  })
  .superRefine((values, ctx) => {
    if (
      values.maxAmountPerPayment.length === 0 &&
      values.windows.length === 0
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["maxAmountPerPayment"],
        message: "Set a cap per payment, a budget, or both",
      })
      return
    }

    const seen = new Set<number>()
    values.windows.forEach((window, index) => {
      const seconds = windowSecondsOf(window)
      if (seconds === null) {
        ctx.addIssue({
          code: "custom",
          path: ["windows", index, "customCount"],
          message: "A whole number, e.g. 2",
        })
        return
      }
      if (seconds > MAX_WINDOW_SECONDS) {
        ctx.addIssue({
          code: "custom",
          path: ["windows", index, "customCount"],
          message: "At most 10 years",
        })
      }
      if (seen.has(seconds)) {
        ctx.addIssue({
          code: "custom",
          path: ["windows", index, "windowSeconds"],
          message: "This period already has a budget",
        })
      }
      seen.add(seconds)
    })
  })

export type PaymentSpendRuleFormSchemaType = z.infer<
  typeof paymentSpendRuleFormSchema
>

// PaymentSpendRuleFormField names any form control, including one budget's field.
export type PaymentSpendRuleFormField =
  FieldPath<PaymentSpendRuleFormSchemaType>
