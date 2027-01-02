<script setup lang="ts">
import { computed } from 'vue'
import type { Category } from '../../backend/types'
import LineIcon from '../../components/LineIcon.vue'
import { asCategory } from './categories'

// Each category has its own outline, so it reads at 16px without colour:
// colour belongs to the map.
const PATHS: Record<Category, string> = {
  folder: 'M2 4.5h4l1.5 1.5H14v6.5H2z',
  'virtual-disk': 'M4 3.5h8L14 9v3.5H2V9zM2 9h12M11.5 10.75h.01',
  'disk-image': 'M2 8a6 6 0 1 0 12 0a6 6 0 1 0-12 0M6.25 8a1.75 1.75 0 1 0 3.5 0a1.75 1.75 0 1 0-3.5 0',
  archive: 'M2 3h12v3H2zM3 6v7h10V6M6.5 8.5h3',
  video: 'M2 3.5h12v9H2zM6.5 6v4L10 8z',
  image: 'M2 3.5h12v9H2zM2 11l3.5-3.5L10 12M8.5 10.5l2-2L14 12M10.5 6h.01',
  audio:
    'M6 11.5V3.5L12.5 2v8M2.5 11.5a1.75 1.75 0 1 0 3.5 0a1.75 1.75 0 1 0-3.5 0M9 10a1.75 1.75 0 1 0 3.5 0a1.75 1.75 0 1 0-3.5 0',
  document: 'M4 2h5l3 3v9H4zM9 2v3h3M6 8.5h4M6 11h4',
  code: 'M5 4.5L1.5 8L5 11.5M11 4.5L14.5 8L11 11.5M9 3.5l-2 9',
  data: 'M3 4a5 2 0 1 0 10 0a5 2 0 1 0-10 0M3 4v8a5 2 0 0 0 10 0V4M3 8a5 2 0 0 0 10 0',
  executable: 'M2 3h12v10H2zM2 6h12M4 4.5h.01',
  other: 'M4 2h5l3 3v9H4zM9 2v3h3',
}

const props = defineProps<{ category: Category }>()
const d = computed(() => PATHS[asCategory(props.category)])
</script>

<template>
  <LineIcon :d="d" />
</template>
