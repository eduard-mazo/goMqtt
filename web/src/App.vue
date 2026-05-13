<template>
  <div class="app-shell h-screen flex flex-col overflow-hidden bg-base font-body">

    <!-- Top bar -->
    <header class="flex items-center gap-4 px-4 h-12 bg-panel border-b border-border-mid shrink-0">

      <!-- Brand -->
      <div class="flex items-center gap-2.5 shrink-0">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" class="text-cyan-base">
          <path d="M12 2L2 7l10 5 10-5-10-5z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/>
          <path d="M2 17l10 5 10-5"             stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/>
          <path d="M2 12l10 5 10-5"             stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/>
        </svg>
        <span class="font-display font-semibold text-sm tracking-wide text-text-primary">
          MQTT Forge
        </span>
      </div>

      <div class="w-px h-5 bg-border-mid" />

      <!-- Connection badge -->
      <div class="hidden sm:flex items-center gap-2 px-2.5 py-1 rounded-full border"
           :class="store.isConnected
             ? 'border-green-base/40 bg-green-base/8'
             : 'border-border-mid bg-surface'">
        <div :class="['led', store.isConnected ? 'led--green' : 'led--dim']" />
        <span class="font-mono text-xs"
              :class="store.isConnected ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isConnected
              ? (store.status.group + ' / ' + store.status.node)
              : 'Offline' }}
        </span>
      </div>

      <!-- Mobile: simple dot only -->
      <div class="sm:hidden flex items-center gap-1.5">
        <div :class="['led', store.isConnected ? 'led--green' : 'led--dim']" />
        <span class="text-xs font-mono"
              :class="store.isConnected ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isConnected ? 'Online' : 'Offline' }}
        </span>
      </div>

      <div class="flex-1" />

      <!-- Right meta -->
      <div class="hidden md:flex items-center gap-4 text-xs font-mono text-text-dim">
        <span v-if="store.isConnected">{{ store.status.broker }}</span>
        <span v-if="store.isConnected">
          bdSeq <span class="text-text-secondary">{{ store.status.bdSeq }}</span>
        </span>
      </div>

      <!-- Active mode pill -->
      <div v-if="store.isSimRunning || store.isStressRunning || store.isPubRunning"
           class="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-amber-base/10 border border-amber-base/30">
        <div class="led led--amber" />
        <span class="text-xs font-medium text-amber-bright">
          {{ store.isSimRunning ? 'Simulating' : store.isStressRunning ? 'Stress' : 'Publishing' }}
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
