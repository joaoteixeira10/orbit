import { describe, expect, it } from 'vitest'
import { onColor } from './onColor'

describe('onColor', () => {
  it('picks the label that reads better on a colour', () => {
    expect(onColor('#b14d14')).toBe('#ffffff') // Autumn's amber, light
    expect(onColor('#2a72ad')).toBe('#ffffff') // Winter's blue, light
    expect(onColor('#7cc4ff')).toBe('#14110d') // Winter's ice, dark
    expect(onColor('#ffd27a')).toBe('#14110d')
    expect(onColor('#fff')).toBe('#14110d')
    expect(onColor('nope')).toBe('#ffffff')
  })
})
