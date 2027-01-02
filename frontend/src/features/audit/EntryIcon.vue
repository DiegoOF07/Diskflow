<script setup lang="ts">
import type { Node } from '../../backend/types'
import AppIcon from '../../components/AppIcon.vue'
import CategoryIcon from './CategoryIcon.vue'

// A link holds nothing of its own, so it shows that it is one instead of a category.
defineProps<{ node: Node }>()
</script>

<template>
  <AppIcon v-if="node.kind === 'link'" name="link" />
  <CategoryIcon v-else :category="node.category" />
</template>
