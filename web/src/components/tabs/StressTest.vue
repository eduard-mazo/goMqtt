<template>
  <div class="flex flex-col gap-4">

    <!-- Header -->
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-semibold text-base text-text-primary mb-1">Stress Test</h2>
        <p class="text-text-secondary text-sm">Hammer the broker with NDATA messages and measure throughput.</p>
      </div>
      <div class="flex items-center gap-2 shrink-0 ml-4">
        <div :class="['led', store.isStressRunning ? 'led--amber' : 'led--dim']" />
        <span class="text-xs font-medium"
              :class="store.isStressRunning ? 'text-amber-bright' : 'text-text-dim'">
          {{ store.isStressRunning ? 'Active' : 'Idle' }}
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

      <!-- Config -->
      <div class="forge-panel w-full md:w-60 shrink-0">
        <div class="forge-header">Configuration</div>
        <div class="p-3 flex flex-col gap-3">
          <div>
            <label class="forge-label">Rate (msg/s)</label>
            <input v-model.number="cfg.rate" type="number" min="0" max="100000"
                   class="forge-input" placeholder="0 = unlimited"
                   :disabled="store.isStressRunning" />
            <p class="text-text-dim text-xs mt-1.5">0 = as fast as possible</p>
          </div>

          <div>
            <label class="forge-label">Duration</label>
            <input v-model="cfg.duration" class="forge-input"
                   placeholder="30s" :disabled="store.isStressRunning" />
          </div>

          <div class="flex gap-2 pt-1">
            <button v-if="!store.isStressRunning"
                    class="btn-amber flex-1"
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

      <!-- Stats -->
      <div class="flex-1 flex flex-col gap-3 min-w-0">

        <!-- Current rate — hero metric -->
        <div class="stat-item">
          <div class="stat-item__label">Current Rate</div>
          <div class="font-mono text-amber-bright leading-none" style="font-size: 2.25rem">
            {{ formatRate(store.stressStats?.rate ?? 0) }}
          </div>
          <div class="stat-item__unit">msg/s</div>
        </div>

        <!-- Secondary stats grid -->
        <div class="grid grid-cols-2 gap-2">
          <div class="stat-item">
            <div class="stat-item__label">Published</div>
            <div class="stat-item__value">{{ (store.stressStats?.published ?? 0).toLocaleString() }}</div>
            <div class="stat-item__unit flex items-center gap-2">
              messages
              <span v-if="(store.stressStats?.failureCount ?? 0) > 0"
                    class="text-red-bright">
                · {{ store.stressStats?.failureCount }} failed
              </span>
            </div>
          </div>
          <div class="stat-item">
            <div class="stat-item__label">Elapsed</div>
            <div class="stat-item__value">{{ (store.stressStats?.elapsedSec ?? 0).toFixed(1) }}</div>
            <div class="stat-item__unit">seconds</div>
          </div>
          <div class="stat-item">
            <div class="stat-item__label">Data Volume</div>
            <div class="stat-item__value">{{ formatBytes(store.stressStats?.totalBytes ?? 0) }}</div>
            <div class="stat-item__unit">estimated</div>
          </div>
          <div class="stat-item">
            <div class="stat-item__label">Avg Rate</div>
            <div class="stat-item__value">
              {{ store.stressStats && store.stressStats.elapsedSec > 0
                  ? formatRate(store.stressStats.published / store.stressStats.elapsedSec)
                  : '—' }}
            </div>
            <div class="stat-item__unit">overall</div>
          </div>
        </div>

        <!-- Progress bar -->
        <div v-if="store.isStressRunning" class="forge-panel p-3">
          <div class="flex justify-between text-xs font-mono text-text-secondary mb-2">
            <span>Progress</span>
            <span>{{ progressPct.toFixed(0) }}%</span>
          </div>
          <div class="h-1.5 bg-surface rounded-full overflow-hidden">
            <div class="h-full bg-amber-base rounded-full transition-all duration-500"
                 :style="{ width: progressPct + '%' }" />
          </div>
        </div>

        <!-- Status line -->
        <div class="flex items-center gap-2.5 px-3 py-2 rounded-lg border border-border-mid">
          <div v-if="store.stressStats?.running"   class="w-2 h-2 rounded-full bg-amber-bright animate-pulse" />
          <div v-else-if="store.stressStats"        class="w-2 h-2 rounded-full bg-green-bright" />
          <div v-else                               class="w-2 h-2 rounded-full bg-border-mid" />
          <span class="font-mono text-xs text-text-secondary">
            {{ store.stressStats?.running  ? 'Test in progress…'
               : store.stressStats         ? 'Test complete'
                                           : 'Awaiting start' }}
          </span>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore }  from '@/stores/mqtt'
import { formatBytes, formatRate } from '@/lib/utils'

const store = useMqttStore()
const cfg   = ref({ rate: 1000, duration: '30s' })

const progressPct = computed(() => {
  const s = store.stressStats
  if (!s) return 0
  const m = cfg.value.duration.match(/^(\d+)/)
  const totalSec = m ? parseInt(m[1]) : 30
  return Math.min(100, (s.elapsedSec / totalSec) * 100)
})

async function start() { await store.startStress({ rate: cfg.value.rate, duration: cfg.value.duration }) }
async function stop()  { await store.stopStress() }
</script>
