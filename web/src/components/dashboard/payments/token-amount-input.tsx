import type React from "react"

import { Input } from "@/components/ui/input"

import type { TokenAmountUnits } from "./use-token-amount-units"

type Props = Omit<React.ComponentProps<"input">, "value" | "onChange"> & {
  units: TokenAmountUnits
  value: string
  onChange: (value: string) => void
  // onKeystrokeError reports a refused keystroke, or null once one is accepted.
  onKeystrokeError: (message: string | null) => void
}

// TokenAmountInput types an amount in the units useTokenAmountUnits picked, refusing any other keystroke.
export default function TokenAmountInput({
  units,
  value,
  onChange,
  onKeystrokeError,
  disabled,
  ...props
}: Props) {
  return (
    <Input
      {...props}
      value={value}
      inputMode={units.mode === "token" ? "decimal" : "numeric"}
      disabled={disabled || !units.ready}
      onChange={(event) => {
        const result = units.accept(event.target.value)
        if ("error" in result) {
          onKeystrokeError(result.error)
          return
        }
        onKeystrokeError(null)
        onChange(result.value)
      }}
    />
  )
}
