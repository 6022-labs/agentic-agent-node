import React from "react"
import { Loader2, Pencil, Plus } from "lucide-react"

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
import { DocsLink } from "@/components/dashboard/docs-link"
import type { FormCompletionResult } from "@/models/api/validation-error"

type Props<Values, Field extends string> = {
  // editLabel set means the dialog edits a rule (pencil trigger) instead of adding one.
  editLabel?: string
  addLabel: string
  title: string
  description: string
  // docsAnchor is the payments guide section linked after the description.
  docsAnchor?: string
  formId: string
  // result "saved" closes the dialog; anything else keeps the typed values for a retry.
  onSave: (values: Values) => Promise<FormCompletionResult<Field, "saved">>
  children: (
    onFormComplete: (values: Values) => Promise<FormCompletionResult<Field>>
  ) => React.ReactNode
}

// RuleDialog hosts a rule form, remounted on each open and kept open while saving or refused.
export default function RuleDialog<Values, Field extends string>({
  editLabel,
  addLabel,
  title,
  description,
  docsAnchor,
  formId,
  onSave,
  children,
}: Props<Values, Field>) {
  const [open, setOpen] = React.useState(false)
  const [formKey, setFormKey] = React.useState(0)
  const [saving, setSaving] = React.useState(false)

  const onFormComplete = async (
    values: Values
  ): Promise<FormCompletionResult<Field>> => {
    setSaving(true)
    try {
      const { error, result } = await onSave(values)
      if (result === "saved") setOpen(false)
      return { error }
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        // Closing mid-save would unmount the form and lose the save's error.
        if (saving) return
        if (next) setFormKey((key) => key + 1)
        setOpen(next)
      }}
    >
      <DialogTrigger asChild>
        {editLabel !== undefined ? (
          <Button variant="ghost" size="icon-sm" aria-label={editLabel}>
            <Pencil />
          </Button>
        ) : (
          <Button size="sm">
            <Plus />
            {addLabel}
          </Button>
        )}
      </DialogTrigger>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            {description} <DocsLink page="agent/payments" anchor={docsAnchor} />
          </DialogDescription>
        </DialogHeader>
        <React.Fragment key={formKey}>
          {children(onFormComplete)}
        </React.Fragment>
        <DialogFooter>
          <Button type="submit" form={formId} disabled={saving}>
            {saving ? <Loader2 className="animate-spin" /> : null}
            {editLabel !== undefined ? "Save" : "Add"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
