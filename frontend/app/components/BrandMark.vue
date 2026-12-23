<template>
  <NuxtLink to="/" class="brand" aria-label="EMT Forum 首页">
    <svg viewBox="-1 0 43 36" aria-hidden="true">
      <path
        fill="var(--plane)"
        d="M0 14.2L39.7 .8Q41.6 .1 41 2.4L30.2 34.4Q29.7 36.1 27.9 35L16.9 26.4L14.1 31L13.1 21.7L.3 16.1Q-1.1 15.3 0 14.2Z"
      />
      <path fill="var(--fold)" d="M13.1 21.7L36.2 5.5L17 25.9L14.1 31Z" />
      <path fill="var(--paper)" d="M13.1 21.7L36.2 5.5L15 23.8L14.1 31Z" />
    </svg>
    <span><b>EMT</b> Forum</span>
  </NuxtLink>
</template>
<style scoped>
.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.28em;
  font-family: Ubuntu, sans-serif;
  line-height: 1;
  white-space: nowrap;
  font-size: 25.6px;
  font-weight: 500;
  color: var(--ink);
  flex-shrink: 0;
  letter-spacing: 0;
}
.brand b {
  font-weight: 700;
}
.brand svg {
  width: 1.68em;
  height: 1.41em;
  margin-left: -1px;
}
@media (max-width: 740px) {
  .brand {
    font-size: clamp(17px, 4.7vw, 19.5px);
  }
}
</style>
