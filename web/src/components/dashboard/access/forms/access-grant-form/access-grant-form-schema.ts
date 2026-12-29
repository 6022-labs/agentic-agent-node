import { z } from "zod"

import {
  ACCESS_SCOPES,
  type AccessGrant,
  type AccessLevel,
  type AccessScope,
  type Permissions,
} from "@/models/access-grant"

const addressRegex = /^0x[0-9a-fA-F]{40}$/

// NO_ACCESS stands for an absent scope: a select needs a value for it.
export const NO_ACCESS = "none"

const levelSchema = z.enum([NO_ACCESS, "read", "write"])

export const accessGrantFormSchema = z
  .object({
    kind: z.enum(["wallet", "api_key"]),
    name: z
      .string()
      .trim()
      .min(1, "Name is required")
      .max(64, "At most 64 characters"),
    address: z.string().trim(),
    // A local date ("2027-01-31"), empty for an access that never expires.
    expiresOn: z.string(),
    permissions: z.object({
      identity: levelSchema,
      llm: levelSchema,
      tools: levelSchema,
      memory: levelSchema,
      payments: levelSchema,
      access: levelSchema,
    }),
  })
  .superRefine((data, ctx) => {
    if (data.kind === "wallet" && !addressRegex.test(data.address)) {
      ctx.addIssue({
        code: "custom",
        message: "Must be a 0x-prefixed address",
        path: ["address"],
      })
    }
    if (Object.values(data.permissions).every((level) => level === NO_ACCESS)) {
      ctx.addIssue({
        code: "custom",
        message: "Open at least one area",
        path: ["permissions"],
      })
    }
  })

export type AccessGrantFormSchemaType = z.infer<typeof accessGrantFormSchema>

export type AccessGrantFormField = keyof AccessGrantFormSchemaType

// toExpiresAt keeps the access valid through the whole chosen day, local time.
export const toExpiresAt = (values: AccessGrantFormSchemaType) => {
  if (!values.expiresOn) return null
  return new Date(`${values.expiresOn}T23:59:59`).toISOString()
}

export const toPermissions = (values: AccessGrantFormSchemaType): Permissions =>
  Object.fromEntries(
    Object.entries(values.permissions).filter(
      (entry): entry is [AccessScope, AccessLevel] => entry[1] !== NO_ACCESS
    )
  )

export const toFormValues = (
  grant: AccessGrant | undefined
): AccessGrantFormSchemaType => ({
  kind: grant?.kind === "api_key" ? "api_key" : "wallet",
  name: grant?.name ?? "",
  address: grant?.address ?? "",
  expiresOn: "",
  permissions: Object.fromEntries(
    ACCESS_SCOPES.map(({ value }) => [
      value,
      grant?.permissions[value] ?? NO_ACCESS,
    ])
  ) as AccessGrantFormSchemaType["permissions"],
})
