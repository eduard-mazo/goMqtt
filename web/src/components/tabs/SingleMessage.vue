<template>
  <div class="max-w-lg">
    <h2 class="font-display font-semibold text-base text-text-primary mb-1">Single Message</h2>
    <p class="text-text-secondary text-sm mb-5">
      Publish one Sparkplug B message to the broker.
    </p>

    <!-- Not connected -->
    <div v-if="!store.isConnected"
         class="flex items-center gap-2 p-3 mb-5 rounded-lg border border-amber-base/30 bg-amber-base/5 text-amber-bright text-sm">
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
        <line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>
      </svg>
      Connect to a broker first.
    </div>

    <!-- Topic preview -->
    <div v-if="store.isConnected" class="forge-panel mb-5">
      <div class="forge-header">Topic Preview</div>
      <div class="divide-y divide-border-mid">
        <div v-for="(row, i) in topicRows" :key="i"
             class="flex items-center justify-between px-3 py-2.5">
          <span class="text-xs font-medium text-text-dim uppercase tracking-wider">{{ row.type }}</span>
          <span class="font-mono text-xs text-text-secondary">{{ row.topic }}</span>
        </div>
      </div>
    </div>

    <!-- Message type selector -->
    <div class="mb-5">
      <label class="forge-label">Message Type</label>
      <div class="flex gap-2 mt-2">
        <button v-for="t in messageTypes" :key="t.value"
                :class="[
                  'flex-1 text-sm font-medium py-2 px-3 rounded-lg border transition-colors cursor-pointer',
                  selectedType === t.value
                    ? 'bg-cyan-base border-cyan-base text-white'
                    : 'bg-transparent border-border-mid text-text-secondary hover:text-text-primary hover:border-border-bright'
                ]"
                @click="selectedType = t.value">
          {{ t.label }}
        </button>
      </div>
    </div>

    <!-- Description -->
    <div class="forge-panel p-3 mb-5">
      <p class="text-sm text-text-secondary leading-relaxed">{{ typeDescriptions[selectedType] }}</p>
    </div>

    <!-- Publish -->
    <button class="btn-primary w-full py-2.5 text-sm"
            :disabled="!store.isConnected || publishing"
            @click="publish">
      <span v-if="publishing" class="animate-pulse">Publishing…</span>
      <span v-else>Publish {{ selectedType }}</span>
    </button>

    <!-- Success -->
    <Transition name="slide-up">
      <div v-if="flash"
           class="mt-3 p-3 rounded-lg border border-green-base/40 bg-green-base/8 text-green-bright text-sm text-center font-medium">
        ✓ {{ selectedType }} published successfully
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore } from '@/stores/mqtt'

const store = useMqttStore()
const selectedType = ref<'NBIRTH' | 'NDATA' | 'NDEATH'>('NDATA')
const publishing = ref(false)
const flash = ref(false)

const messageTypes = [
  { value: 'NBIRTH', label: 'NBIRTH' },
  { value: 'NDATA',  label: 'NDATA'  },
  { value: 'NDEATH', label: 'NDEATH' },
] as const

const typeDescriptions: Record<string, string> = {
  NBIRTH: 'Birth certificate — sent on connect. Defines all metric names and initial values with seq=0. Increments bdSeq.',
  NDATA:  'Data update — publishes current valve simulation values with incrementing seq number.',
  NDEATH: 'Death certificate — graceful shutdown notification with QoS=1. Published before disconnect.',
}

const topicRows = computed(() => {
  const s = store.status
  const ns = 'spBv1.0'
  const g = s.group ?? 'plant-floor'
  const n = s.node  ?? 'valve-eon'
  return messageTypes.map(t => ({
    type:  t.label,
    topic: `${ns}/${g}/${t.label}/${n}`,
  }))
})

async function publish() {
  publishing.value = true
  flash.value = false
  await store.publishSingle(selectedType.value)
  publishing.value = false
  if (!store.lastError) {
    flash.value = true
    setTimeout(() => { flash.value = false }, 2500)
  }
}
</script>

<style scoped>
.slide-up-enter-active { transition: all 0.2s ease; }
.slide-up-leave-active { transition: all 0.15s ease; }
.slide-up-enter-from   { opacity: 0; transform: translateY(6px); }
.slide-up-leave-to     { opacity: 0; }
</style>
