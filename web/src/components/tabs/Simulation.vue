<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-bold text-lg uppercase tracking-widest text-text-primary mb-1">
          Valve Simulation
        </h2>
        <p class="text-text-secondary text-sm">
          Equal-percentage valve model with pressure/flow physics.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <div :class="['led', store.isSimRunning ? 'led--green' : 'led--dim']" />
        <span class="font-display text-xs uppercase tracking-wider"
              :class="store.isSimRunning ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isSimRunning ? 'RUNNING' : 'IDLE' }}
        </span>
      </div>
    </div>

    <!-- Not connected -->
    <div v-if="!store.isConnected"
         class="p-3 border border-amber-dim text-amber-bright font-mono text-xs">
      ⚠ Connect to a broker first.
    </div>

    <div class="flex gap-4">
      <!-- Config panel -->
      <div class="forge-panel w-64 shrink-0">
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

          <div class="flex gap-2 mt-1">
            <button v-if="!store.isSimRunning"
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
        </div>
      </div>

      <!-- Live metrics + chart -->
      <div class="flex-1 flex flex-col gap-3 min-w-0">
        <!-- Latest values grid -->
        <div class="grid grid-cols-4 gap-2">
          <div v-for="m in liveMetrics" :key="m.key" class="stat-item">
            <div class="stat-item__label">{{ m.label }}</div>
            <div class="stat-item__value">{{ m.value }}</div>
            <div class="stat-item__unit">{{ m.unit }}</div>
          </div>
        </div>

        <!-- Chart -->
        <div class="forge-panel flex-1 min-h-0">
          <div class="forge-header">Live Waveform</div>
          <div class="p-3 h-56">
            <Line v-if="chartData.datasets.length > 0"
                  :data="chartData"
                  :options="chartOptions"
                  class="!h-full" />
            <div v-else class="h-full flex items-center justify-center">
              <span class="font-mono text-xs text-text-dim">Waiting for simulation data…</span>
            </div>
          </div>
        </div>

        <!-- Digital signals row -->
        <div class="flex items-center gap-2">
          <span class="font-display text-xs text-text-dim uppercase tracking-wider shrink-0">Digital:</span>
          <div class="flex gap-2 flex-wrap">
            <div :class="['signal-badge', latestSP ? 'signal-badge--on' : 'signal-badge--off']">
              SP {{ latestSP ? '1 (OPEN)' : '0 (CLOSED/MID)' }}
            </div>
            <div :class="['signal-badge', dpClass]">
              DP {{ dpLabel }}
            </div>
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

const latestSeq   = computed(() => latestSnap.value?.seq ?? 0)
const latestSP    = computed(() => (latestSnap.value?.metrics['valve_sp'] ?? 0) > 0.5)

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
    { key: 'pos',    label: 'Position',  value: snap?.metrics['position_pct']?.toFixed(1)    ?? '—', unit: '%'   },
    { key: 'pin',    label: 'P.In',      value: snap?.metrics['pressure_in_bar']?.toFixed(2) ?? '—', unit: 'bar' },
    { key: 'pout',   label: 'P.Out',     value: snap?.metrics['pressure_out_bar']?.toFixed(2)?? '—', unit: 'bar' },
    { key: 'flow',   label: 'Flow',      value: snap?.metrics['flow_m3h']?.toFixed(2)        ?? '—', unit: 'm³/h'},
  ]
})

const chartData = computed(() => {
  const history = store.metricsHistory
  const labels = history.map((_, i) => String(i))
  return {
    labels,
    datasets: [
      {
        label: 'Position (%)',
        data: history.map(s => s.metrics['position_pct'] ?? null),
        borderColor: '#00ff7f',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'P.In (bar)',
        data: history.map(s => s.metrics['pressure_in_bar'] ?? null),
        borderColor: '#ffb300',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'P.Out (bar)',
        data: history.map(s => s.metrics['pressure_out_bar'] ?? null),
        borderColor: '#00c8e0',
        borderWidth: 1.5,
        pointRadius: 0,
        tension: 0.3,
      },
      {
        label: 'Flow (m³/h) ÷ 10',
        data: history.map(s => (s.metrics['flow_m3h'] ?? 0) / 10),
        borderColor: '#e88f00',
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
    x: {
      display: false,
    },
    y: {
      grid:  { color: 'rgba(26, 37, 53, 0.8)' },
      ticks: {
        color: '#6a8aaa',
        font:  { family: "'JetBrains Mono', monospace", size: 10 },
      },
      border: { color: '#1a2535' },
    },
  },
  plugins: {
    legend: {
      labels: {
        color: '#6a8aaa',
        font:  { family: "'Outfit', sans-serif", size: 11 },
        boxWidth: 12,
        padding: 12,
      },
    },
    tooltip: {
      backgroundColor: '#0c1219',
      borderColor: '#1a2535',
      borderWidth: 1,
      titleColor: '#c8d8e8',
      bodyColor: '#6a8aaa',
      titleFont: { family: "'Outfit', sans-serif" },
      bodyFont:  { family: "'JetBrains Mono', monospace", size: 11 },
    },
  },
}
</script>
