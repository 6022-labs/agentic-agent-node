import React from "react"
import { toast } from "sonner"
import { Trash2 } from "lucide-react"

import AccessGrantDialog from "@/components/dashboard/access/dialogs/access-grant-dialog"
import ApiKeyDialog, {
  type NewApiKey,
} from "@/components/dashboard/access/dialogs/api-key-dialog"
import ConfirmDialog from "@/components/dashboard/confirm-dialog"
import { DocsLink } from "@/components/dashboard/docs-link"
import SectionLoadState from "@/components/dashboard/section-load-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useAccess } from "@/contexts/access-context"
import { useAgentIdentity } from "@/contexts/agent-identity-context"
import { extractErrorMessage } from "@/lib/api-errors"
import { getAccessToken } from "@/lib/session-tokens"
import { cn, truncateEthAddress } from "@/lib/utils"
import {
  ACCESS_SCOPES,
  allows,
  isSystemGrant,
  type AccessGrant,
  type AccessGrantKind,
  type AccessGrantRole,
} from "@/models/access-grant"
import {
  deleteAccessGrant,
  listAccessGrants,
} from "@/queries/api/access.queries"

const KIND_LABELS: Record<AccessGrantKind, string> = {
  wallet: "wallet",
  api_key: "API key",
}

const SYSTEM_ORDER: AccessGrantRole[] = ["agent", "owner"]

const ownerFirst = (grants: AccessGrant[]) =>
  [...grants].sort(
    (a, b) => SYSTEM_ORDER.indexOf(b.role) - SYSTEM_ORDER.indexOf(a.role)
  )

const hasExpired = (iso: string) => new Date(iso).getTime() <= Date.now()

export default function AccessSection() {
  const { access, can, refresh: refreshAccess } = useAccess()
  const { loading: identityLoading, isMinted } = useAgentIdentity()
  const canWrite = can("access", "write")
  const [grants, setGrants] = React.useState<AccessGrant[] | null>(null)
  const [failed, setFailed] = React.useState(false)
  const [created, setCreated] = React.useState<NewApiKey | null>(null)

  const load = React.useCallback(async () => {
    setFailed(false)
    try {
      const { data } = await listAccessGrants()
      setGrants(ownerFirst(data.grants ?? []))
    } catch (error) {
      setFailed(true)
      toast.error(extractErrorMessage(error, "Failed to load the access list"))
    }
  }, [])

  React.useEffect(() => {
    if (isMinted) void load()
  }, [load, isMinted])

  // The change may be about the signed-in wallet itself.
  const onChanged = async () => {
    const mine = await refreshAccess()
    // Removing your own access signs you out.
    if (!getAccessToken()) return
    if (!mine || allows(mine.permissions, "access", "read")) await load()
  }

  const onDelete = async (grant: AccessGrant) => {
    try {
      await deleteAccessGrant(grant.id)
      toast.success("Access removed")
    } catch (error) {
      toast.error(extractErrorMessage(error, "Failed to remove the access"))
      return
    }
    await onChanged()
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <div>
            <CardTitle>Access</CardTitle>
            <CardDescription>
              Who can see and configure this agent, over this console, the API
              and MCP. Talking to the agent follows the payment rules instead.{" "}
              <DocsLink page="agent/access" />
            </CardDescription>
          </div>
          {canWrite && isMinted ? (
            <AccessGrantDialog
              onSaved={onChanged}
              onApiKey={(name, apiKey) => setCreated({ name, apiKey })}
            />
          ) : null}
        </div>
      </CardHeader>
      <CardContent>
        <SectionLoadState
          notMinted={!identityLoading && !isMinted}
          notMintedDescription="Until the agent is minted, any wallet can sign in and configure it. Access can be managed once it has an owner."
          failed={failed && grants === null}
          failedTitle="Couldn't load the access list"
          onRetry={() => void load()}
          ready={grants !== null}
        >
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Address or key</TableHead>
                <TableHead>Permissions</TableHead>
                <TableHead>Expires</TableHead>
                <TableHead className="w-24" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {grants?.map((grant) => {
                const system = isSystemGrant(grant)
                return (
                  <TableRow
                    key={grant.id}
                    aria-disabled={system || undefined}
                    className={cn(
                      system && "bg-muted/40 text-muted-foreground"
                    )}
                  >
                    <TableCell>
                      <div className="flex items-center gap-2">
                        <span className="font-medium">
                          {system
                            ? grant.role === "owner"
                              ? "Owner"
                              : "Agent"
                            : grant.name}
                        </span>
                        {system ? null : (
                          <Badge variant="outline">
                            {KIND_LABELS[grant.kind]}
                          </Badge>
                        )}
                        {grant.address &&
                        grant.address.toLowerCase() ===
                          access?.callerId.toLowerCase() ? (
                          <Badge variant="secondary">you</Badge>
                        ) : null}
                      </div>
                    </TableCell>
                    <TableCell>
                      <span className="font-mono text-xs" title={grant.address}>
                        {grant.address
                          ? truncateEthAddress(grant.address, 8, 6)
                          : `${grant.keyPrefix}…`}
                      </span>
                    </TableCell>
                    <TableCell>
                      <PermissionBadges grant={grant} />
                    </TableCell>
                    <TableCell>
                      <Expiry grant={grant} />
                    </TableCell>
                    <TableCell className="text-right">
                      {canWrite && !system ? (
                        <>
                          {grant.expiresAt &&
                          hasExpired(grant.expiresAt) ? null : (
                            <AccessGrantDialog
                              grant={grant}
                              onSaved={onChanged}
                            />
                          )}
                          <ConfirmDialog
                            title={`Remove the access of "${grant.name}"?`}
                            description={
                              grant.kind === "api_key"
                                ? "Everything using this key stops working at once. The key cannot be restored."
                                : "This wallet is signed out of the console, the API and MCP at once."
                            }
                            confirmLabel="Remove"
                            onConfirm={() => void onDelete(grant)}
                          >
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              aria-label={`Remove access of ${grant.name}`}
                            >
                              <Trash2 />
                            </Button>
                          </ConfirmDialog>
                        </>
                      ) : null}
                    </TableCell>
                  </TableRow>
                )
              })}
            </TableBody>
          </Table>
        </SectionLoadState>
      </CardContent>
      <ApiKeyDialog created={created} onClose={() => setCreated(null)} />
    </Card>
  )
}

function PermissionBadges({ grant }: { grant: AccessGrant }) {
  if (isSystemGrant(grant)) return <Badge variant="secondary">All access</Badge>
  return (
    <div className="flex flex-wrap gap-1">
      {ACCESS_SCOPES.filter(({ value }) => grant.permissions[value]).map(
        ({ value, label }) => (
          <Badge
            key={value}
            variant={
              grant.permissions[value] === "write" ? "default" : "outline"
            }
          >
            {label}: {grant.permissions[value]}
          </Badge>
        )
      )}
    </div>
  )
}

function Expiry({ grant }: { grant: AccessGrant }) {
  if (isSystemGrant(grant)) {
    return <span className="text-muted-foreground">—</span>
  }
  if (!grant.expiresAt) return <>never</>
  return hasExpired(grant.expiresAt) ? (
    <Badge variant="destructive">expired</Badge>
  ) : (
    <>{new Date(grant.expiresAt).toLocaleDateString()}</>
  )
}
