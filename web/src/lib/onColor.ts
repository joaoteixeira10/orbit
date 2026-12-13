// onColor: white or near-black, whichever reads better on the colour (WCAG
// contrast), for a button's label on an accent that isn't hand-picked (a
// season's or a holiday's). Not a #rgb / #rrggbb: white. The same file in
// Orbit, NTE and PKI Management.
export function onColor(color: string): string {
  let t = color.trim().replace(/^#/, '').toLowerCase()
  if (/^[0-9a-f]{3}$/.test(t)) t = t.replace(/./g, (c) => c + c)
  if (!/^[0-9a-f]{6}$/.test(t)) return '#ffffff'
  const n = parseInt(t, 16)
  const lin = (c: number) => {
    const u = c / 255
    return u <= 0.03928 ? u / 12.92 : ((u + 0.055) / 1.055) ** 2.4
  }
  const L = 0.2126 * lin((n >> 16) & 255) + 0.7152 * lin((n >> 8) & 255) + 0.0722 * lin(n & 255)
  return 1.05 / (L + 0.05) >= (L + 0.05) / 0.05 ? '#ffffff' : '#14110d'
}
