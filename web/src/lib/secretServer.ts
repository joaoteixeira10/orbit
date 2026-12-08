// A saved secret (a password, a token, a key) belongs to the server it was
// given for. The server refuses to keep one when its address now names
// another; the forms empty the field as that happens, and say why.

/** An address's scheme://host[:port], or '' when it isn't one. */
export function serverOf(address: string | undefined): string {
  try {
    const u = new URL((address ?? '').trim())
    return u.host ? `${u.protocol}//${u.host}` : ''
  } catch {
    return ''
  }
}

/** Whether two addresses are on the same server. */
export const sameServer = (a: string | undefined, b: string | undefined) => serverOf(a) === serverOf(b)
