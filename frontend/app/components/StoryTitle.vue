<script setup lang="ts">
const props = defineProps<{ title: string }>()
// Keep a short subtitle together when the title is split across lines on a phone.
const parts = computed(() => props.title.match(/^(.{4,14})([：｜])(.{4,13})$/u))
</script>
<template>
  <template v-if="parts"
    >{{ parts[1] }}<span :class="{ 'seg-vertical': parts[2] === '｜' }">{{ parts[2] }}</span
    ><span class="seg-break" />{{ parts[3] }}</template
  >
  <template v-else>{{ title }}</template>
</template>
