<template>
  <div class="flex flex-col gap-4">

    <!-- Header -->
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-semibold text-base text-text-primary mb-1">Active Publisher</h2>
        <p class="text-text-secondary text-sm">
          Continuously publish NDATA at a fixed interval. Streams live metrics to the UI.
        </p>
      </div>
      <div class="flex items-center gap-2 shrink-0 ml-4">
        <div :class="['led', store.isPubRunning ? 'led--green' : 'led--dim']" />
        <span class="text-xs font-medium"
              :class="store.isPubRunning ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isPubRunning ? 'Publishing' : 'Stopped' }}
        </span>
      </div>
    </div>

    <!-- Not connected -->
    <div v-if="!store.isConnected"
         class="flex items-center gap-2 p-3 rounded-lg border border-amber-base/30 bg-amber-base/5 text-amber-bright text-sm">
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
        <line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>
      </svg>
      Connect to a broker first.
    </div>

    <div class="flex flex-col md:flex-row gap-4">

      <!-- Config panel -->
      <div class="forge-panel w-full md:w-64 shrink-0">
        <div class="forge-header">Configuration</div>
        <div class="p-3 flex flex-col gap-3">

          <!-- Mode selector -->
          <div>
            <label class="forge-label mb-1.5">Publisher Mode</label>
            <div class="flex rounded-md overflow-hidden border border-border-mid text-sm">
              <button
                v-for="m in modes" :key="m.value"
                :disabled="store.isPubRunning"
                :class="[
                  'flex-1 py-1.5 px-2 text-center transition-colors',
                  mode === m.value
                    ? 'bg-cyan-base text-white font-medium'
                    : 'bg-transparent text-text-secondary hover:bg-surface-mid'
                ]"
                @click="mode = m.value">
                {{ m.label }}
              </button>
            </div>
          </div>

          <!-- Valve mode: interval -->
          <div v-if="mode === 'valve'">
            <label class="forge-label">Publish Interval</label>
            <input v-model="valveInterval" class="forge-input"
                   placeholder="500ms" :disabled="store.isPubRunning" />
            <p class="text-text-dim text-xs mt-1.5">e.g. 100ms, 500ms, 1s</p>
          </div>

          <!-- UNS mode: file + interval -->
          <template v-else>
            <div>
              <label class="forge-label">Signal File</label>
              <!-- Hidden real file input -->
              <input ref="fileInputRef" type="file" accept=".log,.txt"
                     class="hidden" @change="onFileChange" />
              <!-- Styled trigger -->
              <button
                type="button"
                :disabled="store.isPubRunning"
                class="w-full flex items-center gap-2 px-3 py-2 rounded-md border border-border-mid
                       bg-surface-mid hover:bg-surface-high text-sm transition-colors text-left
                       disabled:opacity-50 disabled:cursor-not-allowed"
                @click="fileInputRef?.click()">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="shrink-0 text-text-dim">
                  <path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4"/>
                  <polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>
                </svg>
                <span class="truncate font-mono text-xs"
                      :class="unsFileName ? 'text-text-primary' : 'text-text-dim'">
                  {{ unsFileName || 'Choose .log file…' }}
                </span>
              </button>
              <p v-if="unsSignalCount > 0" class="text-green-bright text-xs mt-1.5">
                {{ unsSignalCount }} signals loaded
              </p>
              <p v-else-if="unsFileName" class="text-amber-bright text-xs mt-1.5">
                Reading file…
              </p>
            </div>
            <div>
              <label class="forge-label">Interval (ms)</label>
              <input v-model.number="unsIntervalMs" type="number" min="100" step="100"
                     class="forge-input" placeholder="1000" :disabled="store.isPubRunning" />
            </div>
          </template>

          <div class="flex gap-2 pt-1">
            <button v-if="!store.isPubRunning"
                    class="btn-primary flex-1"
                    :disabled="!store.isConnected"
                    @click="start">
              Start
            </button>
            <button v-else
                    class="btn-danger flex-1"
                    @click="stop">
              Stop
            </button>
          </div>

          <!-- Message counter -->
          <div v-if="store.isPubRunning || messageCount > 0" class="forge-panel p-3">
            <div class="forge-label mb-1.5">Messages Sent</div>
            <div class="font-mono text-2xl text-green-bright">{{ messageCount.toLocaleString() }}</div>
          </div>
        </div>
      </div>

      <!-- Right side: live values + stream -->
      <div class="flex-1 flex flex-col gap-3 min-w-0">

        <!-- Valve mode: fixed 4-metric grid -->
        <div v-if="mode === 'valve'" class="grid grid-cols-2 gap-2">
          <div v-for="m in valveMetrics" :key="m.key" class="stat-item">
            <div class="stat-item__label">{{ m.label }}</div>
            <div class="stat-item__value"
                 :class="store.isPubRunning ? 'text-green-bright' : 'text-text-dim'">
              {{ m.value }}
            </div>
            <div class="stat-item__unit">{{ m.unit }}</div>
          </div>
        </div>

        <!-- UNS mode: dynamic signal grid -->
        <div v-else class="forge-panel">
          <div class="forge-header">Live Signals</div>
          <div class="p-2 max-h-44 overflow-y-auto">
            <div v-if="unsSignalRows.length === 0"
                 class="text-text-dim text-xs p-2 font-mono">Waiting for signals…</div>
            <div v-for="row in unsSignalRows" :key="row.name"
                 class="flex items-center justify-between py-0.5 px-1.5 rounded hover:bg-surface-mid">
              <div class="flex flex-col min-w-0 mr-3">
                <span class="font-mono text-xs text-text-primary truncate">{{ row.name }}</span>
                <span v-if="row.path" class="font-mono text-[10px] text-text-dim truncate">{{ row.path }}</span>
              </div>
              <span class="font-mono text-xs shrink-0"
                    :class="store.isPubRunning ? 'text-green-bright' : 'text-text-dim'">
                {{ row.value }}
              </span>
            </div>
          </div>
        </div>

        <!-- Stream ticker -->
        <div class="forge-panel flex-1">
          <div class="forge-header">Stream</div>
          <div ref="streamRef" class="h-44 overflow-y-auto p-2.5">
            <div v-if="streamLines.length === 0"
                 class="font-mono text-xs text-text-dim p-1">
              Waiting for messages…
            </div>
            <div v-for="(line, i) in streamLines" :key="i"
                 class="font-mono text-xs leading-5.5"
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

const modes = [
  { value: 'valve' as const, label: 'Valve' },
  { value: 'uns'   as const, label: 'UNS'   },
]

const mode           = ref<'valve' | 'uns'>('valve')
const valveInterval  = ref('500ms')
const unsIntervalMs  = ref(1000)
const unsFileName    = ref('')
const unsContent     = ref('')
const unsSignalCount = ref(0)
const fileInputRef   = ref<HTMLInputElement | null>(null)
const messageCount   = ref(0)
const streamLines    = ref<string[]>([])
const streamRef      = ref<HTMLDivElement | null>(null)

const MAX_STREAM = 60

const latestSnap = computed(() => {
  const h = store.metricsHistory
  return h.length > 0 ? h[h.length - 1] : null
})

// Valve mode: fixed 4 metrics
const valveMetrics = computed(() => {
  const snap = latestSnap.value
  return [
    { key: 'pos',  label: 'Position',     value: snap?.metrics['position_pct']?.toFixed(2)    ?? '—', unit: '%'    },
    { key: 'pin',  label: 'Pressure In',  value: snap?.metrics['pressure_in_bar']?.toFixed(3) ?? '—', unit: 'bar'  },
    { key: 'pout', label: 'Pressure Out', value: snap?.metrics['pressure_out_bar']?.toFixed(3)?? '—', unit: 'bar'  },
    { key: 'flow', label: 'Flow Rate',    value: snap?.metrics['flow_m3h']?.toFixed(2)        ?? '—', unit: 'm³/h' },
  ]
})

// UNS mode: all signals from the latest snapshot
const unsSignalRows = computed(() => {
  const snap = latestSnap.value
  if (!snap) return []
  return Object.entries(snap.metrics).map(([name, val]) => ({
    name,
    path: snap.unsPaths?.[name] ?? '',
    value: Number.isInteger(val) ? String(val) : val.toFixed(3),
  }))
})

function fmtTs(ts: number): string {
  const d = new Date(ts)
  const pad = (n: number, l = 2) => String(n).padStart(l, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}.${pad(d.getMilliseconds(), 3)}`
}

watch(() => store.metricsHistory.length, async () => {
  if (!store.isPubRunning) return
  const snap = latestSnap.value
  if (!snap) return

  messageCount.value = snap.seq
  const ts = fmtTs(snap.timestamp)

  let line: string
  if (mode.value === 'uns') {
    const parts = Object.entries(snap.metrics)
      .slice(0, 5)
      .map(([k, v]) => `${k}=${typeof v === 'number' && !Number.isInteger(v) ? v.toFixed(2) : v}`)
    const more = Object.keys(snap.metrics).length > 5 ? ` +${Object.keys(snap.metrics).length - 5} more` : ''
    line = `${ts}  seq=${snap.seq}  ${parts.join('  ')}${more}`
  } else {
    const pos  = snap.metrics['position_pct']?.toFixed(1)    ?? '—'
    const pIn  = snap.metrics['pressure_in_bar']?.toFixed(2) ?? '—'
    const flow = snap.metrics['flow_m3h']?.toFixed(1)        ?? '—'
    line = `${ts}  pos=${pos}%  p.in=${pIn}bar  flow=${flow}m³/h`
  }

  streamLines.value.push(line)
  if (streamLines.value.length > MAX_STREAM) streamLines.value.shift()

  await nextTick()
  if (streamRef.value) streamRef.value.scrollTop = streamRef.value.scrollHeight
})

watch(() => store.isPubRunning, (running) => {
  if (!running) return
  messageCount.value = 0
  streamLines.value  = []
})

function onFileChange(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  unsFileName.value    = file.name
  unsContent.value     = ''
  unsSignalCount.value = 0
  const reader = new FileReader()
  reader.onload = (ev) => {
    const text = ev.target?.result as string
    unsContent.value = text
    // Count non-empty, non-comment lines as a quick signal estimate
    unsSignalCount.value = text.split('\n').filter(l => l.trim() && !l.trimStart().startsWith('#')).length
  }
  reader.readAsText(file)
}

async function start() {
  if (mode.value === 'uns') {
    await store.startPublisher({
      mode: 'uns',
      unsContent: unsContent.value || undefined,
      intervalMs: unsIntervalMs.value,
    })
  } else {
    await store.startPublisher({
      mode: 'valve',
      interval: valveInterval.value,
    })
  }
}

async function stop() { await store.stopPublisher() }
</script>
