<script setup lang="ts">
import { DialogRoot, DialogPortal, DialogContent, DialogOverlay, DialogTitle, DialogClose } from 'reka-ui'
import { X } from '@lucide/vue'
defineProps<{ title: string; width?: number; locked?: boolean }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <DialogRoot :open="true" @update:open="v => !v && !locked && emit('close')">
    <DialogPortal>
      <DialogOverlay class="overlay" />
      <DialogContent
        class="sheet"
        :style="{ '--width': (width || 440) + 'px' }"
        :aria-describedby="undefined"
      >
        <div class="sheet-head">
          <DialogTitle class="flex items-center gap-2"><slot name="icon" />{{ title }}</DialogTitle>
          <DialogClose v-if="!locked" class="icon-btn muted" aria-label="关闭"><X :size="20" /></DialogClose>
        </div>
        <slot />
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: #0a162955;
  backdrop-filter: blur(4px);
  z-index: 110;
}
.sheet {
  z-index: 115;
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  padding: 24px 26px 26px;
  width: min(var(--width), 100% - 30px);
  background: var(--paper);
  border: 1px solid var(--line);
  color: var(--txt);
  max-height: calc(100dvh - 40px);
  overflow: auto;
  border-radius: 16px;
  box-shadow: 0 12px 48px #0c203729;
  outline: none;
}
.sheet-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  font-size: 21px;
  margin-bottom: 18px;
}
@media (max-width: 740px) {
  .sheet {
    padding: 18px 18px 22px;
    max-height: calc(100dvh - 24px);
  }
  .sheet-head {
    font-size: 19px;
  }
}
</style>
