<template>
  <div class="flex flex-col h-full">

    <!-- Panel header -->
    <div class="px-4 py-3 border-b border-border-mid shrink-0">
      <h2 class="font-display font-semibold text-sm tracking-wide text-text-primary">Connection</h2>
    </div>

    <div class="p-4 flex flex-col gap-4 flex-1 overflow-y-auto">

      <!-- Status badge -->
      <div class="flex items-center gap-2 px-3 py-2 rounded-lg border"
           :class="store.isConnected
             ? 'border-green-base/40 bg-green-base/5'
             : 'border-border-mid bg-surface'">
        <div :class="['led', statusLedClass]" />
        <span class="text-sm font-medium"
              :class="store.isConnected ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isConnected ? 'Connected' : 'Disconnected' }}
        </span>
      </div>

      <!-- Error -->
      <div v-if="store.lastError"
           class="text-xs text-red-bright font-mono p-3 rounded-lg border border-red-base/30 bg-red-base/5">
        {{ store.lastError }}
      </div>

      <!-- Form -->
      <div class="flex flex-col gap-3">
        <div>
          <label class="forge-label">Broker URI</label>
          <input v-model="form.broker" class="forge-input"
                 placeholder="tcp://localhost:1883"
                 :disabled="store.isConnected" />
        </div>

        <div>
          <label class="forge-label">Client ID</label>
          <input v-model="form.clientId" class="forge-input"
                 placeholder="go-mqtt-pub"
                 :disabled="store.isConnected" />
        </div>

        <div class="grid grid-cols-2 gap-2">
          <div>
            <label class="forge-label">Username</label>
            <input v-model="form.username" class="forge-input"
                   placeholder="optional"
                   :disabled="store.isConnected" />
          </div>
          <div>
            <label class="forge-label">Password</label>
            <input v-model="form.password" class="forge-input" type="password"
                   placeholder="optional"
                   :disabled="store.isConnected" />
          </div>
        </div>

        <div>
          <label class="forge-label">Group ID</label>
          <input v-model="form.group" class="forge-input"
                 placeholder="plant-floor"
                 :disabled="store.isConnected" />
        </div>

        <div>
          <label class="forge-label">Node ID</label>
          <input v-model="form.node" class="forge-input"
                 placeholder="valve-eon"
                 :disabled="store.isConnected" />
        </div>
      </div>

      <!-- Actions -->
      <button v-if="!store.isConnected"
              class="btn-primary w-full"
              :disabled="connecting"
              @click="connect">
        {{ connecting ? 'Connecting…' : 'Connect' }}
      </button>
      <button v-else
              class="btn-danger w-full"
              @click="disconnect">
        Disconnect
      </button>

      <!-- Node info (when connected) -->
      <div v-if="store.isConnected" class="mt-auto pt-2 border-t border-border-mid">
        <p class="forge-label mb-3">Node Info</p>
        <dl class="grid grid-cols-2 gap-x-3 gap-y-2.5">
          <div v-for="row in nodeInfo" :key="row.label">
            <dt class="text-[11px] text-text-dim uppercase tracking-wider font-medium">{{ row.label }}</dt>
            <dd class="font-mono text-xs text-text-primary mt-0.5 truncate">{{ row.value }}</dd>
          </div>
        </dl>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useMqttStore } from '@/stores/mqtt'

const store = useMqttStore()
const connecting = ref(false)

const form = ref({
  broker:   'tcp://localhost:1883',
  clientId: 'go-mqtt-pub',
  username: '',
  password: '',
  group:    'plant-floor',
  node:     'valve-eon',
})

const statusLedClass = computed(() =>
  store.isConnected ? 'led--green' : 'led--dim'
)

const nodeInfo = computed(() => {
  const s = store.status
  return [
    { label: 'Broker',  value: s.broker   ?? '—' },
    { label: 'Client',  value: s.clientId ?? '—' },
    { label: 'Group',   value: s.group    ?? '—' },
    { label: 'Node',    value: s.node     ?? '—' },
    { label: 'bdSeq',   value: String(s.bdSeq) },
  ]
})

async function connect() {
  connecting.value = true
  await store.connect({
    broker:   form.value.broker,
    clientId: form.value.clientId,
    username: form.value.username || undefined,
    password: form.value.password || undefined,
    group:    form.value.group,
    node:     form.value.node,
  })
  connecting.value = false
}

async function disconnect() {
  await store.disconnect()
}
</script>
