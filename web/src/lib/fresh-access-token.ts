// The mounted session refresh registers here, so a 401 reuses its single refresh path instead of racing it.
type SessionRefresh = {
  refreshNow: () => void
  // isDue tells whether the access token has expired or is about to.
  isDue: () => boolean
}

let sessionRefresh: SessionRefresh | undefined
let waiters: Array<(token: string | null) => void> = []

export const registerSessionRefresh = (refresh: SessionRefresh) => {
  sessionRefresh = refresh
  return () => {
    if (sessionRefresh === refresh) sessionRefresh = undefined
  }
}

export const isAccessTokenDue = () => sessionRefresh?.isDue() ?? false

// requestFreshAccessToken resolves with the next access token, or null when the session could not be refreshed.
export const requestFreshAccessToken = (): Promise<string | null> => {
  if (!sessionRefresh) return Promise.resolve(null)
  const fresh = new Promise<string | null>((resolve) => waiters.push(resolve))
  sessionRefresh.refreshNow()
  return fresh
}

export const settleFreshAccessToken = (token: string | null) => {
  const settled = waiters
  waiters = []
  settled.forEach((resolve) => resolve(token))
}
