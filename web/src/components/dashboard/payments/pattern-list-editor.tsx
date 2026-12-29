import React from "react"
import { Plus, X } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import ConfirmDialog from "@/components/dashboard/confirm-dialog"
import { ANY_PATTERN, isPlainAddressPattern } from "@/lib/token-format"
import { truncateEthAddress } from "@/lib/utils"

import HoverHint from "./hover-hint"
import {
  hasUppercaseHex,
  isValidPattern,
  normalizePattern,
} from "./rule-form-errors"

type Props = {
  label: string
  description?: React.ReactNode
  // inputLabel names the draft input for screen readers.
  inputLabel: string
  // noun is one entry's name in confirmations ("payee", "wallet").
  noun: string
  patterns: string[]
  // onChange applies a new list; a returned message refuses it and keeps the draft.
  onChange: (
    patterns: string[]
  ) => Promise<string | null> | string | null | void
  disabled?: boolean
  // readOnly shows the list without any control to change it.
  readOnly?: boolean
  // allowAnyone offers a button replacing the list with ANY_PATTERN; without it ".*" is refused.
  allowAnyone?: boolean
  // anyoneWarning, when set, is confirmed before anyone replaces a non-empty list.
  anyoneWarning?: string
  // lastRemovalWarning, when set, is confirmed before the last pattern is removed.
  lastRemovalWarning?: string
  // empty renders in place of the chips when the list is empty.
  empty?: React.ReactNode
}

// PatternListEditor edits a list of addresses or full-match regexes as chips.
export default function PatternListEditor({
  label,
  description,
  inputLabel,
  noun,
  patterns,
  onChange,
  disabled = false,
  readOnly = false,
  allowAnyone = false,
  anyoneWarning,
  lastRemovalWarning,
  empty,
}: Props) {
  const [draft, setDraft] = React.useState("")
  const [error, setError] = React.useState<string | null>(null)
  const isAnyone = patterns.includes(ANY_PATTERN)

  const apply = async (next: string[]): Promise<boolean> => {
    const refusal = (await onChange(next)) ?? null
    setError(refusal)
    return refusal === null
  }

  const add = async () => {
    const pattern = normalizePattern(draft.trim())
    // Enter bypasses the button's disabled state, so a save in flight is checked here.
    if (pattern.length === 0 || disabled) return
    if (!isValidPattern(pattern)) {
      setError("Not a valid regex")
      return
    }
    if (pattern === ANY_PATTERN && !allowAnyone) {
      setError('".*" matches everyone; pick Anyone instead')
      return
    }
    if (patterns.includes(pattern) || (await apply([...patterns, pattern]))) {
      setError(null)
      setDraft("")
    }
  }

  const remove = (index: number) =>
    void apply(patterns.filter((_, other) => other !== index))

  const anyoneButton = (
    <Button
      type="button"
      variant="outline"
      size="sm"
      disabled={disabled}
      onClick={
        anyoneWarning && patterns.length > 0
          ? undefined
          : () => void apply([ANY_PATTERN])
      }
    >
      Allow anyone
    </Button>
  )

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <div>
          <p className="text-sm font-medium">
            {label}
            {patterns.length > 5 ? ` (${patterns.length})` : ""}
          </p>
          {description ? (
            <p className="text-xs text-muted-foreground">{description}</p>
          ) : null}
        </div>
        {readOnly || !allowAnyone || isAnyone ? null : anyoneWarning &&
          patterns.length > 0 ? (
          <ConfirmDialog
            title={`Replace ${patterns.length} ${patterns.length === 1 ? noun : `${noun}s`} with anyone?`}
            description={anyoneWarning}
            confirmLabel="Allow anyone"
            onConfirm={() => void apply([ANY_PATTERN])}
          >
            {anyoneButton}
          </ConfirmDialog>
        ) : (
          anyoneButton
        )}
      </div>
      {patterns.length === 0 ? (
        empty
      ) : (
        <div className="flex max-h-24 flex-wrap items-center gap-1 overflow-y-auto">
          {patterns.map((pattern, index) => {
            const removeButton = (
              <button
                type="button"
                aria-label={`Remove ${pattern}`}
                disabled={disabled}
                onClick={
                  lastRemovalWarning && patterns.length === 1
                    ? undefined
                    : () => remove(index)
                }
              >
                <X className="size-3" />
              </button>
            )
            return (
              <HoverHint
                key={`${index}:${pattern}`}
                className="inline-flex max-w-full min-w-0"
                content={<span className="font-mono break-all">{pattern}</span>}
              >
                <Badge
                  variant={pattern === ANY_PATTERN ? "default" : "outline"}
                  className="max-w-full gap-1 font-mono text-xs"
                >
                  <span className="truncate">
                    {pattern === ANY_PATTERN
                      ? "anyone"
                      : isPlainAddressPattern(pattern)
                        ? truncateEthAddress(pattern)
                        : pattern}
                  </span>
                  {readOnly ? null : lastRemovalWarning &&
                    patterns.length === 1 ? (
                    <ConfirmDialog
                      title={`Remove the last ${noun}?`}
                      description={lastRemovalWarning}
                      confirmLabel="Remove"
                      onConfirm={() => remove(index)}
                    >
                      {removeButton}
                    </ConfirmDialog>
                  ) : (
                    removeButton
                  )}
                </Badge>
              </HoverHint>
            )
          })}
        </div>
      )}
      {/* ".*" already covers everyone, so nothing else can be added beside it. */}
      {readOnly || isAnyone ? null : (
        <div className="flex items-center gap-2">
          <Input
            className="font-mono text-xs"
            aria-label={inputLabel}
            placeholder="0x… or a regex"
            value={draft}
            onChange={(event) => {
              setDraft(event.target.value)
              setError(null)
            }}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault()
                void add()
              }
            }}
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={disabled || draft.trim().length === 0}
            onClick={() => void add()}
          >
            <Plus />
            Add
          </Button>
        </div>
      )}
      {!isAnyone && hasUppercaseHex(draft) ? (
        <p className="text-xs text-amber-700 dark:text-amber-400">
          Addresses are matched in lowercase; write hex digits in lowercase.
        </p>
      ) : null}
      {error ? (
        <p className="text-sm text-destructive dark:text-red-400">{error}</p>
      ) : null}
    </div>
  )
}
