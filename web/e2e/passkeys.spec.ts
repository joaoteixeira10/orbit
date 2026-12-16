import { test, expect } from '@playwright/test'

// Signed out, the sign-in page offers passkeys in the username field by
// itself. Asking the browser for one ends whatever request is waiting, so an
// offer that comes back late must not be made once the button was pressed.
// The browser's passkey window is a stand-in here: it waits for ever.
test('the passkey button is not ended by a late offer in the username field', async ({ page }) => {
  await page.addInitScript(() => {
    const asked: string[] = []
    Object.assign(window, { asked })
    PublicKeyCredential.isConditionalMediationAvailable = () => Promise.resolve(true)
    navigator.credentials.get = (o) => {
      asked.push(o?.mediation === 'conditional' ? 'offer' : 'button')
      return new Promise((_, no) => o?.signal?.addEventListener('abort', () => no(o.signal!.reason)))
    }
  })
  const begin = '**/api/v1/auth/webauthn/login/begin'
  let letGo!: () => void
  const held = new Promise<void>((d) => (letGo = d))
  let cameBack!: () => void
  const late = new Promise<void>((d) => (cameBack = d))
  await page.route(begin, async (route) => {
    await held
    await route.fulfill({ response: await route.fetch() })
    cameBack()
  }, { times: 1 })

  const offer = page.waitForRequest(begin)
  await page.goto('/login')
  await offer
  const button = page.getByRole('button', { name: 'Sign in with a passkey' })
  await button.click()
  const asked = () => page.evaluate(() => (window as unknown as { asked: string[] }).asked)
  await expect.poll(asked).toEqual(['button'])
  letGo()
  await late
  await page.waitForTimeout(300) // what must not happen: a second request
  expect(await asked()).toEqual(['button'])
  await expect(button).toBeDisabled() // still waiting for the passkey
})
