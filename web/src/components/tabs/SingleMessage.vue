<template>
  <div class="max-w-lg">
    <h2 class="font-display font-bold text-lg uppercase tracking-widest text-text-primary mb-1">
      Single Message
    </h2>
    <p class="text-text-secondary text-sm mb-5">
      Publish one Sparkplug B message to the broker.
    </p>

    <!-- Not connected warning -->
    <div v-if="!store.isConnected"
         class="p-3 border border-amber-dim text-amber-bright font-mono text-xs mb-5">
      ⚠ Connect to a broker first.
    </div>

    <!-- Topic preview -->
    <div v-if="store.isConnected" class="forge-panel p-3 mb-5">
      <div class="forge-header -m-3 mb-3">Topic Preview</div>
      <div v-for="(row, i) in topicRows" :key="i"
           class="flex items-center justify-between py-1.5 border-b border-border-dim last:border-0">
        <span class="font-display text-xs uppercase tracking-wider text-text-dim">{{ row.type }}</span>
        <span class="font-mono text-xs text-text-secondary">{{ row.topic }}</span>
      </div>
    </div>

    <!-- Message type selector -->
    <div class="mb-5">
      <label class="forge-label">Message Type</label>
      <div class="flex gap-2 mt-1.5">
        <button v-for="t in messageTypes" :key="t.value"
                :class="[
                  'btn-primary flex-1 text-xs',
                  selectedType === t.value ? 'bg-green-base/10' : ''
                ]"
                :style="selectedType === t.value ? { borderColor: '#00ff7f' } : {}"
                @click="selectedType = t.value">
          {{ t.label }}
        </button>
      </div>
    </div>

    <!-- Type description -->
    <div class="forge-panel p-3 mb-5 text-xs text-text-secondary font-body">
      {{ typeDescriptions[selectedType] }}
    </div>

    <!-- Publish button -->
    <button class="btn-primary w-full text-base py-3"
            :disabled="!store.isConnected || publishing"
            @click="publish">
      <span v-if="publishing" class="animate-pulse">PUBLISHING…</span>
      <span v-else">PUBLISH {{ selectedType }}</span>
    </button>

    <!-- Success flash -->
    <div v-if="flash"
         class="mt-3 p-2 border border-green-base text-green-bright font-mono text-xs text-center animate-flicker">
      ✓ {{ selectedType }} published successfully
    </div>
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
  const n = s.node ?? 'valve-eon'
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
