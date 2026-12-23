<script setup lang="ts">
const model = defineModel<boolean>({ required: true })
defineProps<{ label: string }>()
</script>
<template>
  <button
    type="button"
    :aria-label="label"
    class="toggle"
    role="switch"
    :aria-checked="model"
    @click="model = !model"
  >
    <span />
  </button>
</template>
<style scoped>
.toggle {
  width: 35px;
  height: 20px;
  border-radius: 20px;
  background: var(--axis);
  padding: 2px;
  display: flex;
  align-items: center;
}
.toggle span {
  height: 16px;
  width: 16px;
  border-radius: 100%;
  background: var(--paper);
  box-shadow: 0 1px 3px #20345324;
  transition: transform 0.2s;
}
.toggle[aria-checked='true'] {
  background: var(--accent);
}
.toggle[aria-checked='true'] span {
  transform: translateX(15px);
  background: var(--on);
}
</style>
