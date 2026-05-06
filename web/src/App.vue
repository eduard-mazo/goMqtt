<template>
  <div class="app-shell h-screen flex flex-col overflow-hidden bg-base font-body">
    <!-- CRT scanline overlay -->
    <div class="crt-overlay" />

    <!-- Top bar -->
    <header class="flex items-center gap-4 px-4 py-2 bg-void border-b border-border-dim shrink-0">
      <div class="flex items-center gap-2">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" class="text-green-bright">
          <path d="M12 2L2 7l10 5 10-5-10-5z" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/>
          <path d="M2 17l10 5 10-5" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/>
          <path d="M2 12l10 5 10-5" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/>
        </svg>
        <span class="font-display font-bold tracking-[0.3em] uppercase text-sm text-green-bright text-green-glow">
          MQTT FORGE
        </span>
      </div>

      <div class="h-4 w-px bg-border-dim" />

      <div class="flex items-center gap-2">
        <div :class="['led', store.isConnected ? 'led--green' : 'led--dim']" />
        <span class="font-display text-xs tracking-wider uppercase"
              :class="store.isConnected ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isConnected ? store.status.group + ' :: ' + store.status.node : 'OFFLINE' }}
        </span>
      </div>

      <div class="flex-1" />

      <div class="flex items-center gap-3 text-xs font-mono text-text-secondary">
        <span v-if="store.isConnected" class="text-text-dim">
          {{ store.status.broker }}
        </span>
        <span v-if="store.isConnected" class="text-text-dim">
          bdSeq: <span class="text-amber-bright">{{ store.status.bdSeq }}</span>
        </span>
      </div>

      <div v-if="store.isSimRunning || store.isStressRunning || store.isPubRunning"
           class="flex items-center gap-1.5">
        <div class="led led--amber" />
        <span class="font-display text-xs uppercase tracking-wider text-amber-bright">
          {{ store.isSimRunning ? 'SIMULATING' : store.isStressRunning ? 'STRESS' : 'PUBLISHING' }}
        </span>
      </div>
    </header>

    <!-- Main content -->
    <main class="flex flex-1 overflow-hidden">
      <Dashboard />
    </main>
  </div>
</template>

<script setup lang="ts">
import { useMqttStore } from '@/stores/mqtt'
import Dashboard from '@/views/Dashboard.vue'

const store = useMqttStore()
</script>
