<template>
  <div class="flex flex-col gap-4">
    <div class="flex items-start justify-between">
      <div>
        <h2 class="font-display font-bold text-lg uppercase tracking-widest text-text-primary mb-1">
          Stress Test
        </h2>
        <p class="text-text-secondary text-sm">
          Hammer the broker with NDATA messages and measure throughput.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <div :class="['led', store.isStressRunning ? 'led--amber' : 'led--dim']" />
        <span class="font-display text-xs uppercase tracking-wider"
              :class="store.isStressRunning ? 'text-amber-bright' : 'text-text-dim'">
          {{ store.isStressRunning ? 'ACTIVE' : 'IDLE' }}
        </span>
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
            <label class="forge-label">Rate (msg/s)</label>
            <input v-model.number="cfg.rate" type="number" min="0" max="100000"
                   class="forge-input" placeholder="0 = unlimited"
                   :disabled="store.isStressRunning" />
            <p class="text-text-dim text-xs mt-1">0 = as fast as possible</p>
          </div>

          <div>
            <label class="forge-label">Duration</label>
            <input v-model="cfg.duration" class="forge-input"
                   placeholder="30s" :disabled="store.isStressRunning" />
          </div>

          <div class="flex gap-2 mt-2">
            <button v-if="!store.isStressRunning"
                    class="btn-amber flex-1"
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

      <!-- Live stats -->
      <div class="flex-1 flex flex-col gap-3">
        <!-- Big numbers grid -->
        <div class="grid grid-cols-2 gap-2">
          <div class="stat-item col-span-2">
            <div class="stat-item__label">Current Rate</div>
            <div class="stat-item__value text-amber-bright" style="font-size:2.5rem">
              {{ formatRate(store.stressStats?.rate ?? 0) }}
            </div>
          </div>
          <div class="stat-item">
            <div class="stat-item__label">Total Published</div>
            <div class="stat-item__value flex items-baseline justify-between">
              <span>{{ (store.stressStats?.published ?? 0).toLocaleString() }}</span>
              <span :class="['text-sm transition-colors', (store.stressStats?.failureCount ?? 0) > 0 ? 'text-red-bright' : 'text-text-dim']">
                {{ store.stressStats?.failureCount ?? 0 }} failures
              </span>
            </div>
            <div class="stat-item__unit">messages</div>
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
              {{
                store.stressStats && store.stressStats.elapsedSec > 0
                  ? formatRate(store.stressStats.published / store.stressStats.elapsedSec)
                  : '—'
              }}
            </div>
            <div class="stat-item__unit">overall</div>
          </div>
        </div>

        <!-- Progress bar (when running) -->
        <div v-if="store.isStressRunning" class="forge-panel p-3">
          <div class="flex justify-between text-xs font-mono text-text-secondary mb-2">
            <span>Progress</span>
            <span>{{ progressPct.toFixed(0) }}%</span>
          </div>
          <div class="h-2 bg-surface border border-border-dim overflow-hidden">
            <div class="h-full bg-amber-base transition-all duration-500"
                 :style="{ width: progressPct + '%' }" />
          </div>
        </div>

        <!-- Status indicator -->
        <div class="forge-panel p-3 flex items-center gap-3">
          <div v-if="store.stressStats?.running"
               class="w-2 h-2 rounded-full bg-amber-bright animate-pulse" />
          <div v-else-if="store.stressStats"
               class="w-2 h-2 rounded-full bg-green-bright" />
          <div v-else class="w-2 h-2 rounded-full bg-border-mid" />
          <span class="font-mono text-xs text-text-secondary">
            {{
              store.stressStats?.running  ? 'Test in progress…'
              : store.stressStats         ? 'Test complete'
                                          : 'Awaiting start'
            }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore } from '@/stores/mqtt'
import { formatBytes, formatRate } from '@/lib/utils'

const store = useMqttStore()

const cfg = ref({ rate: 1000, duration: '30s' })

const progressPct = computed(() => {
  const s = store.stressStats
  if (!s) return 0
  const durationMatch = cfg.value.duration.match(/^(\d+)/)
  const totalSec = durationMatch ? parseInt(durationMatch[1]) : 30
  return Math.min(100, (s.elapsedSec / totalSec) * 100)
})

async function start() {
  await store.startStress({ rate: cfg.value.rate, duration: cfg.value.duration })
}
async function stop() { await store.stopStress() }
</script>
