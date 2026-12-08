import { describe, expect, it } from 'vitest'
import { sameServer, serverOf } from './secretServer'

describe('a secret and its server', () => {
  it('reads the server of an address', () => {
    expect(serverOf(' https://Ntfy.lan:8443/a?b ')).toBe('https://ntfy.lan:8443')
    expect(serverOf('https://ntfy.lan@evil.test/')).toBe('https://evil.test')
    expect(serverOf('ntfy.lan')).toBe('')
    expect(serverOf(undefined)).toBe('')
  })
  it('tells the same server from another', () => {
    expect(sameServer('https://ntfy.lan', 'https://NTFY.lan/push/')).toBe(true)
    expect(sameServer('https://ntfy.lan', 'http://ntfy.lan')).toBe(false)
    expect(sameServer('https://ntfy.lan', 'https://ntfy.lan:8443')).toBe(false)
    expect(sameServer('https://ntfy.lan', '')).toBe(false)
  })
})
