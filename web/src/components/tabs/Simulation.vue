<template>
  <div class="flex flex-col gap-4">

    <!-- Header -->
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-semibold text-base text-text-primary mb-1">Valve Simulation</h2>
        <p class="text-text-secondary text-sm">Equal-percentage valve model with pressure/flow physics.</p>
      </div>
      <div class="flex items-center gap-2 shrink-0 ml-4">
        <div :class="['led', store.isSimRunning ? 'led--green' : 'led--dim']" />
        <span class="text-xs font-medium"
              :class="store.isSimRunning ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isSimRunning ? 'Running' : 'Idle' }}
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

    <!-- Config + live data -->
    <div class="flex flex-col md:flex-row gap-4">

      <!-- Config panel -->
      <div class="forge-panel w-full md:w-60 shrink-0">
        <div class="forge-header">Parameters</div>
        <div class="p-3 flex flex-col gap-3">
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="forge-label">Cycles</label>
              <input v-model.number="cfg.cycles" type="number" min="1" max="100"
                     class="forge-input" :disabled="store.isSimRunning" />
            </div>
            <div>
              <label class="forge-label">Steps</label>
              <input v-model.number="cfg.steps" type="number" min="5" max="200"
                     class="forge-input" :disabled="store.isSimRunning" />
            </div>
          </div>

          <div>
            <label class="forge-label">Interval</label>
            <input v-model="cfg.interval" class="forge-input"
                   placeholder="500ms" :disabled="store.isSimRunning" />
          </div>

          <div>
            <label class="forge-label">Noise (0–1)</label>
            <input v-model.number="cfg.noise" type="number" step="0.01" min="0" max="1"
                   class="forge-input" :disabled="store.isSimRunning" />
          </div>

          <div>
            <label class="forge-label">Signals (CSV)</label>
            <input v-model="cfg.signals" class="forge-input"
                   placeholder="default" :disabled="store.isSimRunning" />
          </div>

          <div class="flex gap-2 pt-1">
            <button v-if="!store.isSimRunning"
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
        </div>
      </div>

      <!-- Live metrics + chart -->
      <div class="flex-1 flex flex-col gap-3 min-w-0">

        <!-- Metrics grid -->
        <div class="grid grid-cols-2 md:grid-cols-4 gap-2">
          <div v-for="m in liveMetrics" :key="m.key" class="stat-item">
            <div class="stat-item__label">{{ m.label }}</div>
            <div class="stat-item__value">{{ m.value }}</div>
            <div class="stat-item__unit">{{ m.unit }}</div>
          </div>
        </div>

        <!-- Chart -->
        <div class="forge-panel flex-1 min-h-0">
          <div class="forge-header">Live Waveform</div>
          <div class="p-3 h-52">
            <Line v-if="chartData.datasets.length > 0"
                  :data="chartData"
                  :options="chartOptions"
                  class="!h-full" />
            <div v-else class="h-full flex items-center justify-center">
              <span class="font-mono text-xs text-text-dim">Waiting for simulation data…</span>
            </div>
          </div>
        </div>

        <!-- Digital signals -->
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-xs font-medium text-text-dim uppercase tracking-wider shrink-0">Digital:</span>
          <div :class="['signal-badge', latestSP ? 'signal-badge--on' : 'signal-badge--off']">
            SP {{ latestSP ? '1 (OPEN)' : '0 (CLOSED/MID)' }}
          </div>
          <div :class="['signal-badge', dpClass]">
            DP {{ dpLabel }}
          </div>
          <span v-if="latestSeq" class="ml-auto font-mono text-xs text-text-dim">
            seq {{ latestSeq }}
          </span>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Line } from 'vue-chartjs'
import {
  Chart as ChartJS, CategoryScale, LinearScale, PointElement,
  LineElement, Title, Tooltip, Legend,
} from 'chart.js'
import { useMqttStore } from '@/stores/mqtt'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Title, Tooltip, Legend)

const store = useMqttStore()

const cfg = ref({
  cycles:   3,
  steps:    20,
  interval: '500ms',
  noise:    0.02,
  signals:  '',
})

async function start() {
  await store.startSimulation({
    cycles:   cfg.value.cycles,
    steps:    cfg.value.steps,
    interval: cfg.value.interval,
    noise:    cfg.value.noise,
    signals:  cfg.value.signals || undefined,
  })
}
async function stop() { await store.stopSimulation() }

const latestSnap = computed(() => {
  const h = store.metricsHistory
  return h.length > 0 ? h[h.length - 1] : null
})

const latestSeq = computed(() => latestSnap.value?.seq ?? 0)
const latestSP  = computed(() => (latestSnap.value?.metrics['valve_sp'] ?? 0) > 0.5)

const dpLabel = computed(() => {
  const v = latestSnap.value?.metrics['valve_dp'] ?? 0
  return v === 1 ? '01 (OPEN)' : v === 2 ? '10 (CLOSED)' : '00 (INDET)'
})
const dpClass = computed(() => {
  const v = latestSnap.value?.metrics['valve_dp'] ?? 0
  return v === 1 ? 'signal-badge--on' : v === 2 ? 'signal-badge--off' : 'signal-badge'
})

const liveMetrics = computed(() => {
  const snap = latestSnap.value
  return [
    { key: 'pos',  label: 'Position', value: snap?.metrics['position_pct']?.toFixed(1)    ?? '—', unit: '%'    },
    { key: 'pin',  label: 'P.In',     value: snap?.metrics['pressure_in_bar']?.toFixed(2) ?? '—', unit: 'bar'  },
    { key: 'pout', label: 'P.Out',    value: snap?.metrics['pressure_out_bar']?.toFixed(2)?? '—', unit: 'bar'  },
    { key: 'flow', label: 'Flow',     value: snap?.metrics['flow_m3h']?.toFixed(2)        ?? '—', unit: 'm³/h' },
  ]
})

const chartData = computed(() => {
  const history = store.metricsHistory
  const labels  = history.map((_, i) => String(i))
  return {
    labels,
    datasets: [
      {
        label: 'Position (%)',
        data: history.map(s => s.metrics['position_pct'] ?? null),
        borderColor: '#4ADE80',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'P.In (bar)',
        data: history.map(s => s.metrics['pressure_in_bar'] ?? null),
        borderColor: '#FBBF24',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'P.Out (bar)',
        data: history.map(s => s.metrics['pressure_out_bar'] ?? null),
        borderColor: '#60A5FA',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'Flow (m³/h) ÷ 10',
        data: history.map(s => (s.metrics['flow_m3h'] ?? 0) / 10),
        borderColor: '#F59E0B',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
        borderDash: [4, 2],
      },
    ],
  }
})

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  animation: false as const,
  interaction: { mode: 'index' as const, intersect: false },
  scales: {
    x: { display: false },
    y: {
      grid:   { color: 'rgba(51, 65, 85, 0.5)' },
      ticks:  { color: '#64748B', font: { family: "'IBM Plex Mono', monospace", size: 10 } },
      border: { color: '#334155' },
    },
  },
  plugins: {
    legend: {
      labels: {
        color: '#94A3B8',
        font:  { family: "'IBM Plex Sans', sans-serif", size: 11 },
        boxWidth: 12,
        padding: 12,
      },
    },
    tooltip: {
      backgroundColor: '#1E293B',
      borderColor:     '#334155',
      borderWidth: 1,
      titleColor:  '#F1F5F9',
      bodyColor:   '#94A3B8',
      titleFont: { family: "'IBM Plex Sans', sans-serif" },
      bodyFont:  { family: "'IBM Plex Mono', monospace", size: 11 },
    },
  },
}
</script>
