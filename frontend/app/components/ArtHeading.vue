<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
defineProps<{ title: string; subtitle?: string; image?: string; back?: string }>()
const store = useForumStore()
</script>
<template>
  <header class="art-heading">
    <img alt="" :src="'/art/' + (image || (store.dark ? 'night' : 'day')) + '.webp'" />
    <div class="text">
      <NuxtLink v-if="back" class="action mb-2" :to="back"><ArrowLeft :size="16" />返回分区</NuxtLink>
      <h1><slot name="icon" />{{ title }}</h1>
      <p v-if="subtitle">{{ subtitle }}</p>
      <slot />
    </div>
  </header>
</template>
<style scoped>
.art-heading {
  position: relative;
  min-height: 175px;
  display: flex;
  align-items: center;
  border-radius: 14px;
  overflow: hidden;
  background: var(--paper);
  margin-bottom: 24px;
  box-shadow: var(--shadow);
  border: 1px solid var(--line);
}
.art-heading img {
  position: absolute;
  inset: 0 0 0 auto;
  width: 75%;
  height: 100%;
  object-fit: cover;
  object-position: center 60%;
  mask-image: linear-gradient(to right, transparent 0%, #0002 12%, black 56%);
}
.text {
  position: relative;
  padding: 28px 35px;
  max-width: 65%;
  overflow-wrap: anywhere;
}
.text h1 {
  font-size: 27px;
  line-height: 1.38;
  display: flex;
  gap: 12px;
  align-items: center;
}
.text p {
  color: var(--txt);
  font-size: 15px;
  margin-top: 9px;
  line-height: 1.75;
}
.text :deep(.btn) {
  margin-top: 17px;
}
@media (max-width: 740px) {
  .art-heading {
    min-height: 142px;
    margin-bottom: 16px;
  }
  .text {
    padding: 18px;
    max-width: 90%;
  }
  .text h1 {
    font-size: 22px;
  }
  .text p {
    font-size: 14px;
    margin-top: 6px;
  }
  .art-heading img {
    width: 80%;
    mask-image: linear-gradient(to right, transparent, #0002 44%, #000a);
  }
}
</style>
