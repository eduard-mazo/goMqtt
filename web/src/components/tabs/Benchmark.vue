<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-bold text-lg uppercase tracking-widest text-text-primary mb-1">
          Benchmark
        </h2>
        <p class="text-text-secondary text-sm">
          Measure publish latency over N messages. Results stream via WebSocket.
        </p>
      </div>
      <div class="flex items-center gap-2" v-if="store.benchmarkRunning">
        <div class="led led--amber" />
        <span class="font-display text-xs uppercase tracking-wider text-amber-bright">Running</span>
      </div>
    </div>

    <div v-if="!store.isConnected"
         class="p-3 border border-amber-dim text-amber-bright font-mono text-xs">
      ⚠ Connect to a broker first.
    </div>

    <div class="flex gap-4">
      <!-- Config -->
      <div class="forge-panel w-64 shrink-0">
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
            <p class="text-text-dim text-xs mt-1">delay between publishes</p>
          </div>

          <div class="mt-2">
            <p class="text-text-dim text-xs mb-2">
              Estimated duration:
              <span class="font-mono text-text-secondary">~{{ estimatedDuration }}</span>
            </p>
          </div>

          <button class="btn-primary w-full"
                  :disabled="!store.isConnected || store.benchmarkRunning"
                  @click="run">
            {{ store.benchmarkRunning ? 'RUNNING…' : 'RUN BENCHMARK' }}
          </button>
        </div>
      </div>

      <!-- Results -->
      <div class="flex-1">
        <!-- Running state -->
        <div v-if="store.benchmarkRunning"
             class="forge-panel p-6 flex items-center justify-center gap-3">
          <div class="flex gap-1">
            <div v-for="i in 4" :key="i"
                 class="w-1.5 h-6 bg-amber-base animate-pulse"
                 :style="{ animationDelay: `${i * 0.15}s` }" />
          </div>
          <span class="font-mono text-sm text-amber-bright">Measuring publish latency…</span>
        </div>

        <!-- Results grid -->
        <div v-else-if="store.benchmarkResult" class="flex flex-col gap-3">
          <!-- Banner -->
          <div class="forge-panel forge-panel--active p-4">
            <div class="forge-header -m-4 mb-4">Results</div>
            <div class="grid grid-cols-3 gap-3">
              <div class="stat-item col-span-3">
                <div class="stat-item__label">Throughput</div>
                <div class="stat-item__value text-green-bright" style="font-size:2rem">
                  {{ store.benchmarkResult.msgsPerSec.toFixed(0) }}
                </div>
                <div class="stat-item__unit">msg/s (based on total time)</div>
              </div>

              <div class="stat-item">
                <div class="stat-item__label">Min Latency</div>
                <div class="stat-item__value">{{ store.benchmarkResult.minMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Avg Latency</div>
                <div class="stat-item__value">{{ store.benchmarkResult.avgMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Max Latency</div>
                <div class="stat-item__value text-amber-bright">{{ store.benchmarkResult.maxMs.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P50 Latency</div>
                <div class="stat-item__value">{{ store.benchmarkResult.p50Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P90 Latency</div>
                <div class="stat-item__value">{{ store.benchmarkResult.p90Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P95 Latency</div>
                <div class="stat-item__value">{{ store.benchmarkResult.p95Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">P99 Latency</div>
                <div class="stat-item__value text-amber-bright">{{ store.benchmarkResult.p99Ms.toFixed(3) }}</div>
                <div class="stat-item__unit">ms</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Total Time</div>
                <div class="stat-item__value">{{ (store.benchmarkResult.totalMs / 1000).toFixed(2) }}</div>
                <div class="stat-item__unit">seconds</div>
              </div>
              <div class="stat-item">
                <div class="stat-item__label">Messages</div>
                <div class="stat-item__value">{{ store.benchmarkResult.count }}</div>
                <div class="stat-item__unit">published</div>
              </div>
            </div>
          </div>

          <!-- Latency bar visualization -->
          <div class="forge-panel p-3">
            <div class="forge-header -m-3 mb-3">Latency Profile</div>
            <div class="flex items-end gap-1 h-14">
              <div v-for="(bar, i) in latencyBars" :key="i"
                   :class="['flex-1 transition-all duration-300', bar.class]"
                   :style="{ height: bar.pct + '%' }"
                   :title="bar.label" />
            </div>
            <div class="flex justify-between mt-1 text-[10px] font-mono text-text-dim">
              <span>min</span><span>p50</span><span>avg</span><span>p90</span><span>p95</span><span>p99</span><span>max</span>
            </div>
          </div>
        </div>

        <!-- Idle state -->
        <div v-else class="forge-panel p-6 flex items-center justify-center">
          <span class="font-mono text-sm text-text-dim">Configure and run a benchmark to see results.</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore } from '@/stores/mqtt'

const store = useMqttStore()

const cfg = ref({ count: 100, interval: '10ms', concurrency: 1 })

const estimatedDuration = computed(() => {
  const intervalMatch = cfg.value.interval.match(/^(\d+)/)
  const intervalMs = intervalMatch ? parseInt(intervalMatch[1]) : 10
  const totalMs = (cfg.value.count * intervalMs) / (cfg.value.concurrency || 1)
  if (totalMs < 1000) return `${totalMs.toFixed(0)}ms`
  return `${(totalMs / 1000).toFixed(1)}s`
})

const latencyBars = computed(() => {
  const r = store.benchmarkResult
  if (!r) return []
  const range = r.maxMs - r.minMs || 1
  const bars = [
    { label: `Min: ${r.minMs.toFixed(2)}ms`, v: r.minMs, class: 'bg-green-dim' },
    { label: `P50: ${r.p50Ms.toFixed(2)}ms`, v: r.p50Ms, class: 'bg-green-base' },
    { label: `Avg: ${r.avgMs.toFixed(2)}ms`, v: r.avgMs, class: 'bg-cyan-base' },
    { label: `P90: ${r.p90Ms.toFixed(2)}ms`, v: r.p90Ms, class: 'bg-amber-dim' },
    { label: `P95: ${r.p95Ms.toFixed(2)}ms`, v: r.p95Ms, class: 'bg-amber-base' },
    { label: `P99: ${r.p99Ms.toFixed(2)}ms`, v: r.p99Ms, class: 'bg-red-base' },
    { label: `Max: ${r.maxMs.toFixed(2)}ms`, v: r.maxMs, class: 'bg-red-bright' },
  ]
  return bars.map(b => ({
    label: b.label,
    pct: ((b.v - r.minMs) / range) * 90 + 10,
    class: b.class
  }))
})

async function run() {
  await store.runBenchmark({
    count: cfg.value.count,
    interval: cfg.value.interval,
    concurrency: cfg.value.concurrency
  })
}
</script>
