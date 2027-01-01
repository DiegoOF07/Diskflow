<script setup lang="ts">
// A line icon drawn on a 16px grid in the text colour, so it follows the theme
// (emoji look different on every system and ignore it).
defineProps<{ d: string }>()
</script>

<template>
  <svg class="icon" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false">
    <path :d="d" />
  </svg>
</template>

<style scoped>
.icon {
  flex: none;
  vertical-align: -3px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.4;
  stroke-linejoin: round;
  stroke-linecap: round;
}
</style>
