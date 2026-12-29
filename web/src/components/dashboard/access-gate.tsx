import { AlertTriangle, Loader2, RefreshCw } from "lucide-react"
import { Navigate, Outlet, useLocation } from "react-router-dom"

import EmptyState from "@/components/dashboard/empty-state"
import { allNavItems } from "@/components/dashboard/nav-items"
import { Button } from "@/components/ui/button"
import { useAccess } from "@/contexts/access-context"

// AccessGate shows a page only to a caller who may read it, else sends them to the first page they may.
export default function AccessGate() {
  // The router also matches a trailing slash.
  const pathname = useLocation().pathname.replace(/\/+$/, "")
  const { access, failed, can, refresh } = useAccess()

  if (!access) {
    return failed ? (
      <EmptyState
        icon={AlertTriangle}
        title="Couldn't load your access"
        action={
          <Button variant="outline" size="sm" onClick={() => void refresh()}>
            <RefreshCw />
            Retry
          </Button>
        }
      />
    ) : (
      <Loader2 className="m-auto size-6 animate-spin text-muted-foreground" />
    )
  }

  const readable = allNavItems.filter(
    (item) => !item.scope || can(item.scope, "read")
  )
  const known = allNavItems.some((item) => item.path === pathname)
  if (known && !readable.some((item) => item.path === pathname)) {
    return <Navigate to={readable[0].path} replace />
  }
  return <Outlet />
}
