// An event theme's pack (lib/eventThemes.ts, from the theme shelf) as a
// holiday-style look: the same tokens, tiles and falling effect the holiday
// and season themes use (stores/holiday.ts applies it), built from the
// pack's few colours. It is one look: the same tokens in light and dark —
// the app follows the pack's scheme while it's on (stores/prefs.ts).
import { fromAccents, type Look, type Particles } from '@/lib/holidayThemes'
import type { EventPack } from '@/lib/eventThemes'

const mix = (a: string, b: string, pct: number) => `color-mix(in srgb, ${a} ${pct}%, ${b})`
const fade = (a: string, pct: number) => mix(a, 'transparent', pct)

// The pack's falling pictures as the holiday themes' particles (an app may
// take them without the pack's colours: NTE does).
export function eventParticles(p: EventPack): Particles | null {
  const pt = p.particles
  if (!pt || !pt.pictures.length) return null
  return {
    kind: pt.kind,
    count: pt.count,
    viewBox: '0 0 10 10',
    shapes: pt.pictures,
    colors: [''],
    size: pt.size,
    dur: pt.seconds,
    spin: pt.spin ? 'slow' : undefined,
    opacity: [0.7, 1],
    images: true,
  }
}

// The pack as a look, when it brings colours (null otherwise: the app keeps
// its own look, with only the parts it takes).
export function eventLook(p: EventPack): Look | null {
  const c = p.colors
  if (!c) return null
  const a2 = c.accent2 ?? c.accent
  const a3 = c.accent3 ?? a2
  const tokens = fromAccents(p.scheme, {
    bg: c.bg,
    side: c.side ?? c.bg,
    card: c.card,
    field: c.field ?? mix(c.card, c.text, 90),
    text: c.text,
    muted: c.muted ?? mix(c.text, c.bg, 65),
    faint: c.faint ?? mix(c.text, c.bg, 38),
    a1: c.accent,
    a2,
    a3,
    late: c.late ?? '#ff5a5a',
    check: mix(c.text, c.bg, 30),
    switchOff: mix(c.text, c.bg, 18),
    glow: fade(c.accent, 12),
    thread: fade(c.accent, 45),
    wire: mix(c.text, c.bg, 25),
    chipBg: fade(c.accent, 13),
    chipText: c.accent,
    chipLine: fade(c.accent, 30),
  })
  const particles = eventParticles(p) ?? { kind: 'fall', count: 0, viewBox: '0 0 10 10', shapes: [''], colors: [''], size: [0, 0], dur: [1, 1], opacity: [0, 0] }
  return {
    id: 'event',
    tokens: { dark: tokens, light: tokens },
    art: {
      // The selected Today item: white text on the tile. A dark pack fades
      // the picture toward its page; a light one darkens it toward its
      // (dark) text instead, or the white text would vanish on it.
      tile: {
        background: p.tile
          ? `url("${p.tile}")`
          : `linear-gradient(150deg, ${c.accent}, ${p.scheme === 'light' ? mix(c.accent, c.text, 70) : mix(c.accent, c.bg, 55)})`,
        overlay: !p.tile
          ? 'none'
          : p.scheme === 'light'
            ? `linear-gradient(180deg, ${fade(c.text, 45)}, ${fade(c.text, 70)})`
            : `linear-gradient(180deg, transparent 40%, ${fade(c.bg, 55)})`,
      },
      tileIcon: c.accent,
      iconBoxes: {
        // Plain colours: the sidebar draws its icons in them.
        calendar: c.accent, quickNotes: a2, quickDraw: a3,
        myFiles: c.accent, workspace: a2, avatar: a3,
      },
      done: [c.accent, a2, fade(c.accent, 35)],
      bars: [c.accent, a2, a3],
      festiveBar: `repeating-linear-gradient(135deg, ${c.accent} 0 6px, ${a2} 6px 12px)`,
    },
    particles,
  }
}
