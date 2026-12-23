<script setup lang="ts">
import { DropdownMenuRoot, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuPortal } from 'reka-ui'
withDefaults(defineProps<{ align?: 'start' | 'center' | 'end' }>(), { align: 'end' })
</script>
<template>
  <DropdownMenuRoot :modal="false">
    <DropdownMenuTrigger as-child><slot name="trigger" /></DropdownMenuTrigger>
    <DropdownMenuPortal>
      <DropdownMenuContent
        class="menu"
        :align="align"
        :side-offset="7"
        :collision-padding="8"
        @close-auto-focus.prevent
      >
        <slot />
      </DropdownMenuContent>
    </DropdownMenuPortal>
  </DropdownMenuRoot>
</template>
