/* eslint-disable react-refresh/only-export-components */
import React from "react"
import axios from "axios"

import { useAuth } from "@/contexts/auth-context"
import {
  allows,
  type AccessLevel,
  type AccessScope,
  type MyAccess,
} from "@/models/access-grant"
import { getMyAccess } from "@/queries/api/access.queries"

type AccessContextType = {
  // access is null until loaded for the signed-in wallet.
  access: MyAccess | null
  failed: boolean
  can: (scope: AccessScope, level: AccessLevel) => boolean
  // refresh returns the caller's access as it is now, null when it could not be read.
  refresh: () => Promise<MyAccess | null>
}

const AccessContext = React.createContext<AccessContextType | null>(null)

export const AccessProvider: React.FC<{ children: React.ReactNode }> = ({
  children,
}) => {
  const { jwt, user } = useAuth()
  const [loaded, setLoaded] = React.useState<MyAccess | null>(null)
  const [failed, setFailed] = React.useState(false)
  const latestRefresh = React.useRef(0)

  const refresh = React.useCallback(async () => {
    // An answer that arrives late must not replace a newer one.
    const current = ++latestRefresh.current
    if (!jwt) {
      // The same wallet may come back with other permissions.
      setLoaded(null)
      return null
    }
    setFailed(false)
    try {
      const { data } = await getMyAccess()
      if (current === latestRefresh.current) setLoaded(data)
      return data
    } catch {
      if (current === latestRefresh.current) setFailed(true)
      return null
    }
  }, [jwt])

  React.useEffect(() => {
    void refresh()
  }, [refresh])

  // A refused call means the access changed since it was loaded.
  React.useEffect(() => {
    const interceptor = axios.interceptors.response.use(undefined, (error) => {
      if (
        axios.isAxiosError(error) &&
        error.response?.status === 403 &&
        (error.response.data as { code?: unknown } | undefined)?.code ===
          "permission_denied"
      )
        void refresh()
      throw error
    })
    return () => axios.interceptors.response.eject(interceptor)
  }, [refresh])

  // Never show one wallet what was loaded for another.
  const access =
    loaded && loaded.callerId.toLowerCase() === user?.address.toLowerCase()
      ? loaded
      : null

  const can = React.useCallback(
    (scope: AccessScope, level: AccessLevel) =>
      !!access && allows(access.permissions, scope, level),
    [access]
  )

  return (
    <AccessContext.Provider value={{ access, failed, can, refresh }}>
      {children}
    </AccessContext.Provider>
  )
}

export const useAccess = () => {
  const context = React.useContext(AccessContext)
  if (!context)
    throw new Error("useAccess must be used within an AccessProvider")
  return context
}
