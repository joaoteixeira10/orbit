import type { APIToken } from '@/api/types'

// What an API token limited to some workspaces reaches (PORTING 49; the
// server's auth.TokenScope): "me" is the person's own things.
export const PERSONAL = 'me'
export type ScopeLevel = '' | 'read' | 'write'

type T = (k: string, n?: any) => string

// A token's reach as pills ("Home: Read and change"). nameOf names the
// workspaces (the person's own list); without it (Admin, someone else's
// workspaces) they are counted.
export function scopePills(tk: APIToken, t: T, nameOf?: (id: string) => string | undefined): string[] {
  const m = tk.workspaces ?? {}
  const level = (l: string) => t(l === 'write' ? 'settings.tokenScopeWrite' : 'settings.tokenScopeRead')
  const out: string[] = []
  if (m[PERSONAL]) out.push(`${t('settings.tokenScopeMe')}: ${level(m[PERSONAL])}`)
  const ids = Object.keys(m).filter((k) => k !== PERSONAL)
  if (!nameOf) {
    if (ids.length) out.push(t('settings.tokenScopeCount', ids.length))
    return out
  }
  for (const id of ids) out.push(`${nameOf(id) ?? t('settings.tokenScopeGone')}: ${level(m[id])}`)
  return out
}
