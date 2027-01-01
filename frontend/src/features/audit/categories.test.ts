import { expect, it } from 'vitest'
import type { Category } from '../../backend/types'
import { asCategory, CATEGORIES, categoryLabel } from './categories'

it('gives every category its own label', () => {
  const labels = CATEGORIES.map(categoryLabel)
  expect(CATEGORIES).toHaveLength(12)
  expect(labels.every((l) => l.trim() !== '')).toBe(true)
  expect(new Set(labels).size).toBe(labels.length)
})

it('treats a category it does not know as other', () => {
  expect(asCategory('hologram')).toBe('other')
  expect(asCategory('toString')).toBe('other') // not a key of its own
  expect(categoryLabel('hologram' as Category)).toBe(categoryLabel('other'))
})
