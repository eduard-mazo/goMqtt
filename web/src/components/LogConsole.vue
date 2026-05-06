<template>
  <div>
    <!-- Header toggle -->
    <button class="w-full flex items-center gap-2 px-3 py-1.5 hover:bg-surface/50 transition-colors"
            @click="expanded = !expanded">
      <div class="led led--green scale-75" />
      <span class="font-display text-xs uppercase tracking-[0.2em] text-text-secondary">
        System Log
      </span>
      <span class="font-mono text-xs text-text-dim ml-1">
        ({{ store.logs.length }})
      </span>
      <div class="flex-1" />
      <button class="font-display text-[10px] uppercase tracking-wider text-text-dim hover:text-text-secondary px-2 py-0.5 border border-border-dim"
              @click.stop="store.clearLogs()">
        CLEAR
      </button>
      <svg :class="['w-3 h-3 text-text-dim transition-transform', expanded ? 'rotate-180' : '']"
           viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M6 9l6 6 6-6"/>
      </svg>
    </button>

    <!-- Log content -->
    <div v-show="expanded"
         ref="logContainer"
         class="h-28 overflow-y-auto px-3 py-1.5 bg-void">
      <div v-if="store.logs.length === 0"
           class="font-mono text-xs text-text-dim italic">
        — no events —
      </div>
      <div v-for="(entry, i) in store.logs" :key="i"
           :class="['log-line', `log-line--${entry.level}`]">
        <span class="text-text-dim">{{ entry.time }}</span>
        <span class="ml-1.5 text-[10px] uppercase font-display"
              :class="{
                'text-cyan-base': entry.level === 'info',
                'text-amber-bright': entry.level === 'warn',
                'text-red-bright': entry.level === 'error',
              }">
          [{{ entry.level }}]
        </span>
        <span class="ml-1.5">{{ entry.message }}</span>
      </div>
      <!-- Blinking caret -->
      <span class="inline-block w-1.5 h-3 bg-green-bright animate-blink-caret ml-0.5 align-bottom" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import { useMqttStore } from '@/stores/mqtt'

const store = useMqttStore()
const expanded = ref(true)
const logContainer = ref<HTMLDivElement | null>(null)

// Auto-scroll to bottom on new logs
watch(() => store.logs.length, async () => {
  await nextTick()
  if (logContainer.value) {
    logContainer.value.scrollTop = logContainer.value.scrollHeight
  }
})
</script>
