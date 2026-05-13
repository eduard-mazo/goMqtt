<template>
  <div class="flex flex-1 overflow-hidden relative">

    <!-- Mobile backdrop -->
    <Transition name="fade">
      <div v-if="sidebarOpen"
           class="fixed inset-0 bg-black/50 z-10 md:hidden"
           @click="sidebarOpen = false" />
    </Transition>

    <!-- Sidebar: drawer on mobile, static on desktop -->
    <aside :class="[
      'w-72 shrink-0 flex flex-col border-r border-border-mid bg-panel overflow-y-auto',
      'fixed inset-y-0 left-0 z-20 transition-transform duration-200 ease-out',
      'md:static md:inset-y-auto md:left-auto md:z-auto md:translate-x-0',
      sidebarOpen ? 'translate-x-0' : '-translate-x-full',
    ]">
      <ConnectionPanel />
    </aside>

    <!-- Right: tab content -->
    <div class="flex-1 flex flex-col overflow-hidden min-w-0">

      <!-- Mobile top bar (shows connection status + sidebar toggle) -->
      <div class="flex items-center gap-3 px-3 py-2 border-b border-border-mid bg-panel md:hidden shrink-0">
        <button @click="sidebarOpen = !sidebarOpen"
                class="p-1.5 rounded-md text-text-secondary hover:text-text-primary hover:bg-surface transition-colors">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none"
               stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <line x1="3" y1="6"  x2="21" y2="6"  />
            <line x1="3" y1="12" x2="21" y2="12" />
            <line x1="3" y1="18" x2="21" y2="18" />
          </svg>
        </button>
        <div :class="['led shrink-0', store.isConnected ? 'led--green' : 'led--dim']" />
        <span class="text-xs text-text-secondary font-mono truncate">
          {{ store.isConnected
              ? (store.status.group + ' / ' + store.status.node)
              : 'Not connected — tap menu to configure' }}
        </span>
      </div>

      <!-- Tab navigation -->
      <div class="tab-bar shrink-0">
        <button v-for="tab in tabs" :key="tab.id"
                class="tab-item"
                :class="{ 'tab-item--active': activeTab === tab.id }"
                @click="activeTab = tab.id">
          {{ tab.label }}
        </button>
      </div>

      <!-- Tab content -->
      <div class="flex-1 overflow-y-auto p-4 md:p-5">
        <SingleMessage   v-if="activeTab === 'single'"     />
        <Simulation      v-if="activeTab === 'simulation'" />
        <StressTest      v-if="activeTab === 'stress'"     />
        <Benchmark       v-if="activeTab === 'benchmark'"  />
        <ActivePublisher v-if="activeTab === 'publisher'"  />
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useMqttStore } from '@/stores/mqtt'
import ConnectionPanel  from '@/components/ConnectionPanel.vue'
import SingleMessage    from '@/components/tabs/SingleMessage.vue'
import Simulation       from '@/components/tabs/Simulation.vue'
import StressTest       from '@/components/tabs/StressTest.vue'
import Benchmark        from '@/components/tabs/Benchmark.vue'
import ActivePublisher  from '@/components/tabs/ActivePublisher.vue'

const store = useMqttStore()

const sidebarOpen = ref(false)

const tabs = [
  { id: 'single',     label: 'Single Msg'  },
  { id: 'simulation', label: 'Simulation'  },
  { id: 'stress',     label: 'Stress Test' },
  { id: 'benchmark',  label: 'Benchmark'   },
  { id: 'publisher',  label: 'Active Pub'  },
] as const

type TabId = typeof tabs[number]['id']
const activeTab = ref<TabId>('single')
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from,
.fade-leave-to     { opacity: 0; }
</style>
