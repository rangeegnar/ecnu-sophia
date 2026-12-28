<template>
  <aside class="reading-cover" aria-labelledby="reading-title">
    <header>
      <p class="discipline">{{ t('platform.discipline') }}</p>
      <h1 id="reading-title" lang="zh-CN">设计之前，<br />先思考。</h1>
      <p class="translation" lang="en">Before we design, we think.</p>
    </header>
    <div class="reading-index">
      <div class="topics">
        <button
          v-for="(reading, index) in readings"
          :key="index"
          type="button"
          :aria-pressed="active === index"
          aria-controls="reading-question"
          @click="active = index"
        >
          <span aria-hidden="true">{{ String(index + 1).padStart(2, '0') }}</span>
          {{ rt(reading.label) }}
        </button>
      </div>
      <p id="reading-question" aria-live="polite" aria-atomic="true">
        {{ readings[active] && rt(readings[active].question) }}
      </p>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const { t, tm, rt } = useI18n()
const active = ref(0)
const readings = computed(() => tm('platform.readings') as { label: string; question: string }[])
</script>

<style scoped lang="less">
.reading-cover {
  width: 52%;
  box-sizing: border-box;
  min-height: 100%;
  position: sticky;
  top: 0;
  padding: 110px 5.6vw clamp(24px, 5vh, 64px);
  background: var(--sophia-wine);
  color: var(--sophia-cream);
  display: flex;
  flex-direction: column;
  gap: 36px;
  header { margin-block: auto; }
  p, h1 { margin: 0; }
  h1 {
    font: 500 clamp(3rem, 6.45vw, 7.5rem)/1.23 var(--sophia-serif);
    margin: .32em 0 .24em -.04em;
    letter-spacing: .035em;
  }
}
.discipline {
  font-size: var(--app-text-base);
  letter-spacing: .13em;
}
.translation {
  font: italic clamp(1.45rem, 2.25vw, 3rem)/1.25 var(--sophia-latin);
}
.topics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-top: 1px solid color-mix(in srgb, currentColor 38%, transparent);
  button {
    appearance: none;
    margin-top: -1px;
    background: transparent;
    color: inherit;
    opacity: .74;
    border: 0;
    border-top: 2px solid transparent;
    cursor: pointer;
    padding: 14px 2px 18px 0;
    text-align: left;
    font: inherit;
    font-size: var(--app-text-base);
    overflow-wrap: anywhere;
    span {
      display: block;
      font: italic var(--app-text-xl)/1.5 var(--sophia-latin);
      margin-bottom: 6px;
    }
    &:hover, &:focus-visible, &[aria-pressed="true"] { opacity: 1; }
    &:focus-visible { outline: 2px solid currentColor; }
    &[aria-pressed="true"] { border-top-color: currentColor; font-weight: 600; }
  }
}
#reading-question {
  font: var(--app-text-xl)/1.7 var(--sophia-serif);
  min-height: 3.4em;
}
@media (max-width: 768px) {
  .reading-cover {
    width: 100%;
    min-height: auto;
    position: static;
    padding: 36px 6vw;
    gap: 30px;
  }
  .discipline { font-size: var(--app-text-sm); }
  .topics button { font-size: var(--app-text-md); }
}
</style>
