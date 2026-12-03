import type React from "react"
import { AlertTriangle, RefreshCw } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import EmptyState from "@/components/dashboard/empty-state"
import NotMintedState from "@/components/dashboard/not-minted-state"

type Props = {
  notMinted: boolean
  notMintedDescription: string
  failed: boolean
  failedTitle: string
  onRetry: () => void
  ready: boolean
  children: React.ReactNode
}

// SectionLoadState shows why a policy section has nothing to render yet, else its children.
export default function SectionLoadState({
  notMinted,
  notMintedDescription,
  failed,
  failedTitle,
  onRetry,
  ready,
  children,
}: Props) {
  if (notMinted) {
    return <NotMintedState description={notMintedDescription} />
  }
  if (failed) {
    return (
      <EmptyState
        icon={AlertTriangle}
        title={failedTitle}
        action={
          <Button type="button" variant="outline" size="sm" onClick={onRetry}>
            <RefreshCw />
            Retry
          </Button>
        }
      />
    )
  }
  if (!ready) {
    return (
      <div className="space-y-2">
        {[0, 1, 2].map((i) => (
          <Skeleton key={i} className="h-10 w-full" />
        ))}
      </div>
    )
  }
  return <>{children}</>
}
