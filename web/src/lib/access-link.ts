// Keep an access link only in this tab, so removing it from the address bar
// does not strand the user on refresh. Never use localStorage or logs.
export interface AccessLink {
  token: string
  purpose: 'invite' | 'reset' | 'verify'
  savedAt: number
}
const key = 'docuform.access-link'
const maxAge = 30 * 60 * 1000
export function parseAccessLink(hash: string, now = Date.now()): AccessLink | null {
  const params = new URLSearchParams(hash.replace(/^#/, ''))
  const token = params.get('token') || ''
  const purpose = params.get('purpose')
  if (!/^[A-Za-z0-9_-]{43}$/.test(token) || !['invite', 'reset', 'verify'].includes(purpose || '')) return null
  return { token, purpose: purpose as AccessLink['purpose'], savedAt: now }
}
export function readAccessLink(hash: string, storage: Storage | null, now = Date.now()): AccessLink | null {
  if (hash) return parseAccessLink(hash, now)
  try {
    const saved = JSON.parse(storage?.getItem(key) || 'null') as AccessLink | null
    if (!saved || typeof saved.savedAt !== 'number' || saved.savedAt > now || now - saved.savedAt >= maxAge) return null
    return parseAccessLink(`#purpose=${saved.purpose}&token=${saved.token}`, saved.savedAt)
  } catch { return null }
}
export function saveAccessLink(link: AccessLink, storage: Storage | null) {
  if (!storage) return false
  try { storage.setItem(key, JSON.stringify(link)); return true } catch { return false }
}
export function clearAccessLink(storage: Storage | null) {
  try { storage?.removeItem(key) } catch { /* Browser may prohibit storage. */ }
}

export function accessLinkStorage(): Storage | null {
  try { return window.sessionStorage } catch { return null }
}
