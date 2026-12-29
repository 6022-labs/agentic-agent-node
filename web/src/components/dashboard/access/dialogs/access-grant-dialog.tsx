import React from "react"
import { toast } from "sonner"
import { Loader2, Pencil, Plus } from "lucide-react"

import AccessGrantForm, {
  ACCESS_GRANT_FORM_ID,
} from "@/components/dashboard/access/forms/access-grant-form"
import {
  toExpiresAt,
  toPermissions,
  type AccessGrantFormField,
  type AccessGrantFormSchemaType,
} from "@/components/dashboard/access/forms/access-grant-form/access-grant-form-schema"
import { DocsLink } from "@/components/dashboard/docs-link"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { extractErrorMessage, extractValidationError } from "@/lib/api-errors"
import type { AccessGrant } from "@/models/access-grant"
import type { FormCompletionResult } from "@/models/api/validation-error"
import {
  createAccessGrant,
  updateAccessGrant,
} from "@/queries/api/access.queries"

// Where the form shows each field the runtime can refuse.
const FORM_FIELDS: Record<string, AccessGrantFormField> = {
  name: "name",
  address: "address",
  expiresAt: "expiresInDays",
  permissions: "permissions",
}

type Props = {
  // When set, the dialog edits this grant (pencil trigger) instead of adding one.
  grant?: AccessGrant
  onSaved: () => Promise<void> | void
  // onApiKey receives a new key, which the API never returns again.
  onApiKey?: (name: string, apiKey: string) => void
}

export default function AccessGrantDialog({ grant, onSaved, onApiKey }: Props) {
  const [open, setOpen] = React.useState(false)
  const [formKey, setFormKey] = React.useState(0)
  const [saving, setSaving] = React.useState(false)

  const onFormComplete = async (
    values: AccessGrantFormSchemaType
  ): Promise<FormCompletionResult<AccessGrantFormField>> => {
    setSaving(true)
    try {
      const fields = {
        name: values.name,
        permissions: toPermissions(values),
      }
      if (grant) {
        await updateAccessGrant(grant.id, fields)
        toast.success("Access updated")
      } else {
        const { data } = await createAccessGrant({
          ...fields,
          kind: values.kind,
          expiresAt: toExpiresAt(values),
          address: values.kind === "wallet" ? values.address : undefined,
        })
        if (data.apiKey) onApiKey?.(data.name, data.apiKey)
        else toast.success("Access given")
      }
      setOpen(false)
      await onSaved()
      return {}
    } catch (error) {
      const validation = extractValidationError(error)
      const field = validation && FORM_FIELDS[validation.field]
      if (validation && field) {
        return { error: { field, message: validation.message } }
      }
      toast.error(extractErrorMessage(error, "Failed to save the access"))
      return {}
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        // Closing mid-save would lose the save's error.
        if (saving) return
        if (next) setFormKey((key) => key + 1)
        setOpen(next)
      }}
    >
      <DialogTrigger asChild>
        {grant ? (
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`Edit access of ${grant.name}`}
          >
            <Pencil />
          </Button>
        ) : (
          <Button size="sm">
            <Plus />
            Add
          </Button>
        )}
      </DialogTrigger>
      <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{grant ? "Edit access" : "Give access"}</DialogTitle>
          <DialogDescription>
            Choose what this {grant?.kind === "api_key" ? "key" : "access"}{" "}
            opens. Changes apply at once.{" "}
            <DocsLink page="agent/access" anchor="permissions" />
          </DialogDescription>
        </DialogHeader>
        <AccessGrantForm
          key={formKey}
          grant={grant}
          onFormComplete={onFormComplete}
        />
        <DialogFooter>
          <Button type="submit" form={ACCESS_GRANT_FORM_ID} disabled={saving}>
            {saving ? <Loader2 className="animate-spin" /> : null}
            {grant ? "Save" : "Create"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
