import { describe, expect, it } from 'vitest'
import { lineDiff } from './lineDiff'

describe('lineDiff', () => {
  it('keeps the common lines and marks what went and came', () => {
    expect(lineDiff('a\nb\nc', 'a\nx\nc')).toEqual([
      { op: 'same', text: 'a' },
      { op: 'del', text: 'b' },
      { op: 'add', text: 'x' },
      { op: 'same', text: 'c' },
    ])
  })
  it('an empty side is all added or all taken out', () => {
    expect(lineDiff('', 'one\ntwo')).toEqual([{ op: 'add', text: 'one' }, { op: 'add', text: 'two' }])
    expect(lineDiff('gone', '')).toEqual([{ op: 'del', text: 'gone' }])
  })
})
