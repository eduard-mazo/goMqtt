<template>
  <div class="flex flex-1 overflow-hidden">
    <!-- Left: Connection Panel -->
    <aside class="w-72 shrink-0 flex flex-col border-r border-border-dim bg-panel overflow-y-auto">
      <ConnectionPanel />
    </aside>

    <!-- Right: Tab content -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- Tab bar -->
      <div class="tab-bar shrink-0 overflow-x-auto">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          class="tab-item"
          :class="{ 'tab-item--active': activeTab === tab.id }"
          @click="activeTab = tab.id"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tab content -->
      <div class="flex-1 overflow-y-auto p-4">
        <SingleMessage  v-if="activeTab === 'single'"    />
        <Simulation     v-if="activeTab === 'simulation' " />
        <StressTest     v-if="activeTab === 'stress'"     />
        <Benchmark      v-if="activeTab === 'benchmark'"  />
        <ActivePublisher v-if="activeTab === 'publisher'" />
      </div>
    </div>
  </div>

  <!-- Bottom: Log Console -->
  <footer class="border-t border-border-dim shrink-0 bg-void">
    <LogConsole />
  </footer>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import ConnectionPanel  from '@/components/ConnectionPanel.vue'
import LogConsole       from '@/components/LogConsole.vue'
import SingleMessage    from '@/components/tabs/SingleMessage.vue'
import Simulation       from '@/components/tabs/Simulation.vue'
import StressTest       from '@/components/tabs/StressTest.vue'
import Benchmark        from '@/components/tabs/Benchmark.vue'
import ActivePublisher  from '@/components/tabs/ActivePublisher.vue'

const tabs = [
  { id: 'single',     label: 'Single Msg' },
  { id: 'simulation', label: 'Simulation' },
  { id: 'stress',     label: 'Stress Test' },
  { id: 'benchmark',  label: 'Benchmark' },
  { id: 'publisher',  label: 'Active Pub' },
] as const

type TabId = typeof tabs[number]['id']
const activeTab = ref<TabId>('single')
</script>
