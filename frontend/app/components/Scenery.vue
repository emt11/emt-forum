<script setup lang="ts">
const props = defineProps<{ editing?: boolean; full?: boolean }>()
const store = useForumStore()
const video = ref<HTMLVideoElement>()
const visible = ref(true)
const broken = ref(false)
const active = computed(
  () =>
    store.current.motion &&
    !store.paused &&
    visible.value &&
    !(props.editing && store.current.pauseEditing) &&
    (!store.backgroundOpen || props.full),
)
const custom = computed(() => store.scene === 'custom' && !broken.value)
const picture = computed(() =>
  custom.value
    ? mediaURL(store.current.customId, store.current.video)
    : '/art/' + (store.scene === 'custom' ? (store.dark ? 'night' : 'day') : store.scene) + '.webp',
)
const filter = computed(() => ({
  filter: `brightness(${store.current.brightness}%) blur(${store.current.blur}px)`,
  inset: -store.current.blur * 2 + 'px',
}))
function playback() {
  if (!video.value) return
  if (!active.value) video.value.pause()
  else
    video.value.play().catch(e => {
      if (e.name === 'NotAllowedError') store.paused = true
    })
}
watch([() => store.scene, () => store.current.customId], () => {
  broken.value = false
})
watch([active, video], playback, { flush: 'post' })
function update() {
  visible.value = !document.hidden
}
onMounted(() => {
  update()
  document.addEventListener('visibilitychange', update)
})
onBeforeUnmount(() => document.removeEventListener('visibilitychange', update))
function fallback() {
  if (!custom.value) return
  broken.value = true
  store.notify('无法载入此背景，已暂时切换到海风站')
}
</script>
<template>
  <div class="scene" :class="[{ full, editing, still: !active }, store.scene]" aria-hidden="true">
    <div class="scene-art" :style="filter">
      <video
        v-if="custom && store.current.video && store.current.motion"
        :key="store.current.customId"
        ref="video"
        :poster="picture"
        muted
        loop
        playsinline
        preload="none"
        :src="mediaURL(store.current.customId)"
        @error="fallback"
      />
      <img v-else :src="picture" alt="" fetchpriority="high" draggable="false" @error="fallback" />
      <template v-if="store.current.motion && !custom">
        <span v-if="store.scene === 'day' || store.scene === 'night'" class="water">
          <i
            v-for="n in 16"
            :key="n"
            :style="{
              left: ((n * 37) % 100) + '%',
              top: ((n * 29) % 90) + '%',
              animationDelay: -n * 0.413 + 's',
            }"
          />
        </span>
        <span v-if="store.scene !== 'day'" class="halo" />
        <span v-if="store.scene === 'classroom'" class="dust">
          <i
            v-for="n in 17"
            :key="n"
            :style="{
              left: ((n * 31) % 94) + '%',
              top: ((n * 39) % 100) + '%',
              animationDelay: -n * 1.3 + 's',
            }"
          />
        </span>
      </template>
    </div>
  </div>
</template>
<style scoped>
.scene,
.scene-art {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  user-select: none;
}
.scene {
  background: var(--soft);
}
.scene :is(img, video) {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 50% 50%;
}
.scene.full.classroom img {
  object-position: 0 56%;
}
.water {
  position: absolute;
  top: 57%;
  left: 28%;
  height: 12%;
  width: 32%;
}
.water i,
.dust i {
  position: absolute;
  display: block;
  width: 11px;
  height: 2px;
  background: #fffff1;
  opacity: 0;
  border-radius: 100%;
  animation: glint 4.4s ease-in-out infinite;
}
.halo {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at 79.5% 26%, #ffb24752, transparent 6%);
  animation: glow 5.4s ease-in-out infinite alternate;
  mix-blend-mode: screen;
}
.classroom .halo,
.ride .halo {
  background: radial-gradient(circle at 28% 36%, #ffd59b49, transparent 29%);
}
.dust {
  position: absolute;
  inset: 10% 32% 5% 0;
}
.dust i {
  width: 3px;
  height: 3px;
  animation: dust 8s infinite;
}
.still * {
  animation-play-state: paused !important;
}
@keyframes glint {
  0%,
  40%,
  100% {
    opacity: 0;
    transform: scaleX(0.3);
  }
  60% {
    opacity: 0.52;
    transform: scaleX(0.9);
  }
  86% {
    opacity: 0;
    transform: scaleX(1.7);
  }
}
@keyframes glow {
  from {
    opacity: 0.14;
  }
  to {
    opacity: 0.68;
  }
}
@keyframes dust {
  0%,
  100% {
    opacity: 0;
  }
  30% {
    opacity: 0.59;
  }
  90% {
    transform: translate(32px, -52px);
    opacity: 0;
  }
}
@media (max-width: 740px) {
  .scene:not(.full) img {
    object-position: 65% 55%;
  }
}
</style>
