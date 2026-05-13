<template>
  <div class="flex flex-col gap-4">

    <!-- Header -->
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-semibold text-base text-text-primary mb-1">Benchmark</h2>
        <p class="text-text-secondary text-sm">Measure publish latency over N messages. Results stream via WebSocket.</p>
      </div>
      <div v-if="store.benchmarkRunning" class="flex items-center gap-2 shrink-0 ml-4">
        <div class="led led--amber" />
        <span class="text-xs font-medium text-amber-bright">Running</span>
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

      <!-- Config -->
      <div class="forge-panel w-full md:w-60 shrink-0">
        <div class="forge-header">Configuration</div>
        <div class="p-3 flex flex-col gap-3">
          <div>
            <label class="forge-label">Message Count</label>
            <input v-model.number="cfg.count" type="number" min="10" max="10000"
                   class="forge-input" :disabled="store.benchmarkRunning" />
          </div>
          <div>
            <label class="forge-label">Concurrency</label>
            <input v-model.number="cfg.concurrency" type="number" min="1" max="100"
                   class="forge-input" :disabled="store.benchmarkRunning" />
          </div>
          <div>
            <label class="forge-label">Interval</label>
            <input v-model="cfg.interval" class="forge-input"
                   placeholder="10ms" :disabled="store.benchmarkRunning" />
            <p class="text-text-dim text-xs mt-1.5">delay between publishes</p>
          </div>
          <div class="px-1 py-0.5">
            <span class="text-xs text-text-dim">Est. duration: </span>
            <span class="font-mono text-xs text-text-secondary">~{{ estimatedDuration }}</span>
          </div>
          <button class="btn-primary w-full mt-1"
                  :disabled="!store.isConnected || store.benchmarkRunning"
                  @click="run">
            {{ store.benchmarkRunning ? 'Running…' : 'Run Benchmark' }}
          </button>
        </div>
      </div>

      <!-- Results -->
      <div class="flex-1 min-w-0">

        <!-- Running -->
        <div v-if="store.benchmarkRunning"
             class="forge-panel p-8 flex flex-col items-center justify-center gap-3 h-48">
          <div class="flex gap-1.5 items-end">
            <div v-for="i in 5" :key="i"
                 class="w-1.5 rounded-sm bg-amber-base animate-pulse"
                 :style="{ height: (8 + i * 5) + 'px', animationDelay: `${i * 0.12}s` }" />
          </div>
          <span class="font-mono text-sm text-amber-bright">Measuring publish latency…</span>
        </div>

        <!-- Results -->
        <div v-else-if="store.benchmarkResult" class="flex flex-col gap-3">

          <!-- Throughput hero -->
          <div class="forge-panel forge-panel--active p-4">
            <div class="forge-header -mx-4 -mt-4 mb-4 rounded-t-lg rounded-b-none">Results</div>
            <div class="stat-item mb-3">
              <div class="stat-item__label">Throughput</div>
              <div class="font-mono text-green-bright leading-none" style="font-size: 2rem">
                {{ store.benchmarkResult.msgsPerSec.toFixed(0) }}
              </div>
              <div class="stat-item__unit">msg/s (based on total time)</div>
            </div>

            <!-- Latency grid -->
            <div class="grid grid-cols-2 md:grid-cols-3 gap-2">
              <div class="stat-item">
                <div class="stat-item__label">Min</div>
                <div class="stat-item__value text-sm">{{ store.benchmarkResult.minMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Avg</div>
                <div class="stat-item__value text-sm">{{ store.benchmarkResult.avgMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Max</div>
                <div class="stat-item__value text-sm text-amber-bright">{{ store.benchmarkResult.maxMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P50</div>
                <div class="stat-item__value text-sm">{{ store.benchmarkResult.p50Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P90</div>
                <div class="stat-item__value text-sm">{{ store.benchmarkResult.p90Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P99</div>
                <div class="stat-item__value text-sm text-amber-bright">{{ store.benchmarkResult.p99Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Total Time</div>
                <div class="stat-item__value text-sm">{{ (store.benchmarkResult.totalMs / 1000).toFixed(2) }}</div>
                <div class="stat-item__unit">seconds</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Messages</div>
                <div class="stat-item__value text-sm">{{ store.benchmarkResult.count }}</div>
                <div class="stat-item__unit">published</div>
              </div>
            </div>
          </div>

          <!-- Latency bar chart -->
          <div class="forge-panel p-3">
            <div class="forge-header -mx-3 -mt-3 mb-4 rounded-t-lg rounded-b-none">Latency Profile</div>
            <div class="flex items-end gap-1 h-14">
              <div v-for="(bar, i) in latencyBars" :key="i"
                   :class="['flex-1 rounded-sm transition-all duration-300', bar.cls]"
                   :style="{ height: bar.pct + '%' }"
                   :title="bar.label" />
            </div>
            <div class="flex justify-between mt-1.5 text-[10px] font-mono text-text-dim">
              <span>min</span><span>p50</span><span>avg</span><span>p90</span><span>p95</span><span>p99</span><span>max</span>
            </div>
          </div>
        </div>

        <!-- Idle -->
        <div v-else class="forge-panel p-8 flex items-center justify-center h-48">
          <span class="text-sm text-text-dim">Configure and run a benchmark to see results.</span>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore }  from '@/stores/mqtt'

const store = useMqttStore()
const cfg   = ref({ count: 100, interval: '10ms', concurrency: 1 })

const estimatedDuration = computed(() => {
  const m  = cfg.value.interval.match(/^(\d+)/)
  const ms = m ? parseInt(m[1]) : 10
  const total = (cfg.value.count * ms) / (cfg.value.concurrency || 1)
  return total < 1000 ? `${total.toFixed(0)}ms` : `${(total / 1000).toFixed(1)}s`
})

const latencyBars = computed(() => {
  const r = store.benchmarkResult
  if (!r) return []
  const range = r.maxMs - r.minMs || 1
  return [
    { label: `Min: ${r.minMs.toFixed(2)}ms`,  v: r.minMs,  cls: 'bg-green-base/50' },
    { label: `P50: ${r.p50Ms.toFixed(2)}ms`,  v: r.p50Ms,  cls: 'bg-green-base'    },
    { label: `Avg: ${r.avgMs.toFixed(2)}ms`,  v: r.avgMs,  cls: 'bg-cyan-base'     },
    { label: `P90: ${r.p90Ms.toFixed(2)}ms`,  v: r.p90Ms,  cls: 'bg-amber-base'    },
    { label: `P95: ${r.p95Ms.toFixed(2)}ms`,  v: r.p95Ms,  cls: 'bg-amber-bright'  },
    { label: `P99: ${r.p99Ms.toFixed(2)}ms`,  v: r.p99Ms,  cls: 'bg-red-base'      },
    { label: `Max: ${r.maxMs.toFixed(2)}ms`,  v: r.maxMs,  cls: 'bg-red-bright'    },
  ].map(b => ({ ...b, pct: ((b.v - r.minMs) / range) * 90 + 10 }))
})

async function run() {
  await store.runBenchmark({
    count: cfg.value.count,
    interval: cfg.value.interval,
    concurrency: cfg.value.concurrency,
  })
}
</script>
