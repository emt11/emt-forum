<script setup lang="ts">
import { Images, Pause, Play } from '@lucide/vue'
const store = useForumStore()
</script>
<template>
  <section class="landscape" aria-label="背景">
    <div class="canvas"><Scenery /></div>
    <div class="controls">
      <button
        v-if="store.prefs.motion"
        class="player"
        :aria-label="store.paused ? '播放背景' : '暂停背景'"
        @click="store.paused = !store.paused"
      >
        <Play v-if="store.paused" :size="14" fill="currentColor" /><Pause
          v-else
          :size="14"
          fill="currentColor"
        />
      </button>
      <button aria-label="背景设置" class="settings" @click="store.backgroundOpen = true">
        <Images :size="16" /><span class="desktop-only">背景设置</span>
      </button>
    </div>
  </section>
</template>
<style scoped>
.landscape {
  position: relative;
  height: clamp(280px, 23.893vw, 480px);
}
.canvas {
  position: absolute;
  inset: -37px 0 -108px;
}
.canvas:after {
  content: '';
  position: absolute;
  inset: auto 0 -1px;
  height: 105px;
  background: linear-gradient(transparent, var(--bg));
}
.controls {
  position: absolute;
  z-index: 1;
  right: max(30px, (100vw - 1860px)/2);
  bottom: 20px;
  height: 34px;
  display: flex;
  align-items: center;
  background: #fffffff0;
  border: 1px solid #ffffff6b;
  border-radius: 19px;
  box-shadow: 0 2px 8px #10223b30;
  font-size: 13px;
  font-weight: 500;
}
[data-theme='dark'] .controls {
  background: #112033ed;
  border-color: #8191ae66;
}
.controls button {
  display: flex;
  align-items: center;
  gap: 7px;
  justify-content: center;
  height: 100%;
}
.player {
  width: 39px;
  position: relative;
}
.player:after {
  content: '';
  position: absolute;
  right: 0;
  height: 16px;
  width: 1px;
  background: var(--axis);
}
.settings {
  padding: 0 11px 0 10px;
}
@media (max-width: 740px) {
  .landscape {
    height: clamp(138px, 36.72vw, 212px);
  }
  .canvas {
    inset: 0 0 -3px;
  }
  .canvas:after {
    display: none;
  }
  .controls {
    right: 13px;
    bottom: 11px;
    height: 26px;
    color: white;
    border-color: #ffffff54;
    background: #18273cc9;
  }
  .player {
    width: 31px;
  }
  .settings {
    padding: 0 9px 0 8px;
  }
  .controls .lucide {
    width: 13px;
  }
  .player:after {
    height: 12px;
    background: #ffffff55;
  }
}
</style>
