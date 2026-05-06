<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-bold text-lg uppercase tracking-widest text-text-primary mb-1">
          Active Publisher
        </h2>
        <p class="text-text-secondary text-sm">
          Continuously publish NDATA at a fixed interval. Streams live metrics to the UI.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <div :class="['led', store.isPubRunning ? 'led--green' : 'led--dim']" />
        <span class="font-display text-xs uppercase tracking-wider"
              :class="store.isPubRunning ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isPubRunning ? 'PUBLISHING' : 'STOPPED' }}
        </span>
      </div>
    </div>

    <div v-if="!store.isConnected"
         class="p-3 border border-amber-dim text-amber-bright font-mono text-xs">
      ⚠ Connect to a broker first.
    </div>

    <div class="flex gap-4">
      <!-- Config panel -->
      <div class="forge-panel w-64 shrink-0">
        <div class="forge-header">Configuration</div>
        <div class="p-3 flex flex-col gap-3">
          <div>
            <label class="forge-label">Publish Interval</label>
            <input v-model="interval" class="forge-input"
                   placeholder="500ms" :disabled="store.isPubRunning" />
            <p class="text-text-dim text-xs mt-1">
              e.g. 100ms, 500ms, 1s, 5s
            </p>
          </div>

          <div class="flex gap-2 mt-2">
            <button v-if="!store.isPubRunning"
                    class="btn-primary flex-1"
                    :disabled="!store.isConnected"
                    @click="start">
              START
            </button>
            <button v-else
                    class="btn-danger flex-1"
                    @click="stop">
              STOP
            </button>
          </div>

          <!-- Session counter -->
          <div v-if="store.isPubRunning || messageCount > 0"
               class="forge-panel p-3 mt-2">
            <div class="stat-item__label">Messages Sent</div>
            <div class="font-mono text-2xl text-green-bright">{{ messageCount.toLocaleString() }}</div>
          </div>
        </div>
      </div>

      <!-- Live values -->
      <div class="flex-1 flex flex-col gap-3">
        <!-- Live metrics grid -->
        <div class="grid grid-cols-2 gap-2">
          <div v-for="m in liveMetrics" :key="m.key" class="stat-item">
            <div class="stat-item__label">{{ m.label }}</div>
            <div class="stat-item__value" :class="store.isPubRunning ? 'text-green-bright' : 'text-text-dim'">
              {{ m.value }}
            </div>
            <div class="stat-item__unit">{{ m.unit }}</div>
          </div>
        </div>

        <!-- Ticker tape — scrolling metric stream -->
        <div class="forge-panel">
          <div class="forge-header">Stream</div>
          <div ref="streamRef" class="h-36 overflow-y-auto p-2">
            <div v-if="streamLines.length === 0" class="font-mono text-xs text-text-dim p-1">
              Waiting for messages…
            </div>
            <div v-for="(line, i) in streamLines" :key="i"
                 class="font-mono text-xs leading-5"
                 :class="i === streamLines.length - 1 ? 'text-green-bright' : 'text-text-secondary'">
              {{ line }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useMqttStore } from '@/stores/mqtt'

const store = useMqttStore()
const interval = ref('500ms')
const messageCount = ref(0)
const streamLines = ref<string[]>([])
const streamRef = ref<HTMLDivElement | null>(null)

const MAX_STREAM = 60

const latestSnap = computed(() => {
  const h = store.metricsHistory
  return h.length > 0 ? h[h.length - 1] : null
})

const liveMetrics = computed(() => {
  const snap = latestSnap.value
  return [
    { key: 'pos',  label: 'Position',     value: snap?.metrics['position_pct']?.toFixed(2)    ?? '—', unit: '%'   },
    { key: 'pin',  label: 'Pressure In',  value: snap?.metrics['pressure_in_bar']?.toFixed(3) ?? '—', unit: 'bar' },
    { key: 'pout', label: 'Pressure Out', value: snap?.metrics['pressure_out_bar']?.toFixed(3)?? '—', unit: 'bar' },
    { key: 'flow', label: 'Flow Rate',    value: snap?.metrics['flow_m3h']?.toFixed(2)        ?? '—', unit: 'm³/h'},
  ]
})

watch(() => store.metricsHistory.length, async () => {
  if (!store.isPubRunning) return
  const snap = latestSnap.value
  if (!snap) return

  messageCount.value = snap.seq

  const d = new Date(snap.timestamp)
  const ts = `${d.getHours().toString().padStart(2,'0')}:${d.getMinutes().toString().padStart(2,'0')}:${d.getSeconds().toString().padStart(2,'0')}.${d.getMilliseconds().toString().padStart(3,'0')}`
  const pos  = snap.metrics['position_pct']?.toFixed(1)    ?? '—'
  const pIn  = snap.metrics['pressure_in_bar']?.toFixed(2) ?? '—'
  const flow = snap.metrics['flow_m3h']?.toFixed(1)        ?? '—'
  streamLines.value.push(`${ts} │ pos=${pos}% │ p.in=${pIn}bar │ flow=${flow}m³/h`)
  if (streamLines.value.length > MAX_STREAM) streamLines.value.shift()

  await nextTick()
  if (streamRef.value) streamRef.value.scrollTop = streamRef.value.scrollHeight
})

watch(() => store.isPubRunning, (running) => {
  if (!running) return
  messageCount.value = 0
  streamLines.value = []
})

async function start() {
  await store.startPublisher(interval.value)
}
async function stop() { await store.stopPublisher() }
</script>
