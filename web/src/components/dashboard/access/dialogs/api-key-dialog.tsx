import React from "react"
import { toast } from "sonner"
import { Check, Copy } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"

export type NewApiKey = { name: string; apiKey: string }

// ApiKeyDialog shows a new key the only time it is available; an outside click can't dismiss it.
export default function ApiKeyDialog({
  created,
  onClose,
}: {
  created: NewApiKey | null
  onClose: () => void
}) {
  const [copied, setCopied] = React.useState(false)

  const close = () => {
    setCopied(false)
    onClose()
  }

  const copy = async () => {
    if (!created) return
    try {
      // The clipboard is missing on a plain-HTTP origin.
      await navigator.clipboard.writeText(created.apiKey)
      setCopied(true)
    } catch {
      toast.error("Couldn't copy the key. Select it and copy it by hand.")
    }
  }

  return (
    <Dialog open={created !== null} onOpenChange={(next) => !next && close()}>
      <DialogContent
        className="sm:max-w-lg"
        onInteractOutside={(event) => event.preventDefault()}
        onEscapeKeyDown={(event) => event.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle>Copy the API key</DialogTitle>
          <DialogDescription>
            This is the only time the key of "{created?.name}" is shown. Send it
            as a bearer token in the Authorization header.
          </DialogDescription>
        </DialogHeader>
        <div className="flex items-center gap-2">
          <Input
            readOnly
            aria-label="API key"
            className="font-mono text-xs"
            value={created?.apiKey ?? ""}
            onFocus={(event) => event.target.select()}
          />
          <Button
            variant="outline"
            size="icon"
            aria-label={copied ? "Copied" : "Copy the key"}
            onClick={() => void copy()}
          >
            {copied ? <Check /> : <Copy />}
          </Button>
        </div>
        <DialogFooter>
          <Button onClick={close}>Done</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
