import { TriangleAlert } from "lucide-react"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"

import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { ACCESS_SCOPES, type AccessGrant } from "@/models/access-grant"
import type { FormCompletionResult } from "@/models/api/validation-error"
import {
  accessGrantFormSchema,
  NO_ACCESS,
  toFormValues,
  type AccessGrantFormField,
  type AccessGrantFormSchemaType,
} from "./access-grant-form-schema"

export const ACCESS_GRANT_FORM_ID = "access-grant-form"

type Props = {
  // A grant means edit: its kind, address and expiry are fixed.
  grant?: AccessGrant
  onFormComplete: (
    values: AccessGrantFormSchemaType
  ) => Promise<FormCompletionResult<AccessGrantFormField>>
}

export default function AccessGrantForm({ grant, onFormComplete }: Props) {
  const form = useForm<AccessGrantFormSchemaType>({
    resolver: zodResolver(accessGrantFormSchema),
    defaultValues: toFormValues(grant),
  })
  const kind = useWatch({ control: form.control, name: "kind" })
  const tools = useWatch({ control: form.control, name: "permissions.tools" })
  const access = useWatch({ control: form.control, name: "permissions.access" })

  const onSubmit = async (values: AccessGrantFormSchemaType) => {
    const { error } = await onFormComplete(values)
    if (error) {
      form.setError(error.field, { type: "server", message: error.message })
    }
  }

  // An error on the whole group has no control of its own to show it.
  const permissionsError =
    form.formState.errors.permissions?.root?.message ??
    form.formState.errors.permissions?.message

  return (
    <Form {...form}>
      <form
        id={ACCESS_GRANT_FORM_ID}
        onSubmit={form.handleSubmit(onSubmit)}
        className="space-y-4"
      >
        {grant ? null : (
          <FormField
            control={form.control}
            name="kind"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Give access to</FormLabel>
                <Select value={field.value} onValueChange={field.onChange}>
                  <FormControl>
                    <SelectTrigger className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    <SelectItem value="wallet">A wallet</SelectItem>
                    <SelectItem value="api_key">An API key</SelectItem>
                  </SelectContent>
                </Select>
                <FormDescription>
                  {kind === "wallet"
                    ? "Signs in to this console, the API and MCP."
                    : "For scripts and MCP clients. It cannot sign in here, nor pay to talk to the agent."}
                </FormDescription>
              </FormItem>
            )}
          />
        )}
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input
                  placeholder={kind === "wallet" ? "Alice" : "CI pipeline"}
                  {...field}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        {kind === "wallet" ? (
          <FormField
            control={form.control}
            name="address"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Address</FormLabel>
                <FormControl>
                  <Input
                    placeholder="0x…"
                    className="font-mono"
                    {...field}
                    disabled={!!grant}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        ) : null}
        {grant ? null : (
          <FormField
            control={form.control}
            name="expiresInDays"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Expires after (days)</FormLabel>
                <FormControl>
                  <Input inputMode="numeric" placeholder="90" {...field} />
                </FormControl>
                <FormDescription>
                  Leave empty for access that never expires. It cannot be
                  changed later.
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        )}

        <div className="space-y-2">
          <p className="text-sm font-medium">Permissions</p>
          <div className="divide-y rounded-lg border">
            {ACCESS_SCOPES.map((scope) => (
              <FormField
                key={scope.value}
                control={form.control}
                name={`permissions.${scope.value}`}
                render={({ field }) => (
                  <FormItem className="flex items-center justify-between gap-4 px-3 py-2">
                    <div className="min-w-0">
                      <FormLabel>{scope.label}</FormLabel>
                      <FormDescription className="text-xs">
                        {scope.description}
                      </FormDescription>
                    </div>
                    <Select
                      value={field.value}
                      onValueChange={(level) => {
                        field.onChange(level)
                        // The error is on the group, which one row's change does not clear.
                        form.clearErrors("permissions")
                      }}
                    >
                      <FormControl>
                        <SelectTrigger className="w-36 shrink-0">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value={NO_ACCESS}>None</SelectItem>
                        <SelectItem value="read">Read</SelectItem>
                        <SelectItem value="write">Read and write</SelectItem>
                      </SelectContent>
                    </Select>
                  </FormItem>
                )}
              />
            ))}
          </div>
          {permissionsError ? (
            <p className="text-sm text-destructive dark:text-red-400">
              {permissionsError}
            </p>
          ) : null}
        </div>

        {tools === "write" ? (
          <Warning>
            Write access to tools is close to full control: it can let the agent
            run commands on its own machine.
          </Warning>
        ) : null}
        {access === "write" ? (
          <Warning>
            Write access to this page allows giving every other permission,
            including to itself.
          </Warning>
        ) : null}
      </form>
    </Form>
  )
}

function Warning({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex items-start gap-2 rounded-md bg-amber-500/10 p-3 text-sm text-amber-700 dark:text-amber-500">
      <TriangleAlert className="mt-0.5 size-4 shrink-0" />
      <span>{children}</span>
    </div>
  )
}
