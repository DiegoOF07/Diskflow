import type { Category } from '../../backend/types'

// Words the user sees for each category of internal/engine/audit/category.go.
const LABELS: Record<Category, string> = {
  folder: 'carpeta',
  'virtual-disk': 'disco virtual',
  'disk-image': 'imagen de disco',
  archive: 'archivo comprimido',
  video: 'video',
  image: 'imagen',
  audio: 'audio',
  document: 'documento',
  code: 'código',
  data: 'datos',
  executable: 'programa',
  other: 'otro',
}

export const CATEGORIES = Object.keys(LABELS) as Category[]

/** Treats a category this version doesn't know as 'other'. */
export const asCategory = (c: string): Category => (Object.hasOwn(LABELS, c) ? (c as Category) : 'other')

export const categoryLabel = (c: Category): string => LABELS[asCategory(c)]
