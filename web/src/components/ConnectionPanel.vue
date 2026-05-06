<template>
  <div class="flex flex-col h-full">
    <div class="forge-header">Connection</div>

    <div class="p-3 flex flex-col gap-3 flex-1">
      <!-- Connection status indicator -->
      <div class="flex items-center gap-2 p-2 border border-border-dim">
        <div :class="['led', statusLedClass]" />
        <span class="font-display text-xs uppercase tracking-wider"
              :class="store.isConnected ? 'text-green-bright' : 'text-text-dim'">
          {{ store.isConnected ? 'CONNECTED' : 'DISCONNECTED' }}
        </span>
      </div>

      <!-- Error message -->
      <div v-if="store.lastError"
           class="text-xs text-red-bright font-mono p-2 border border-red-base bg-red-base/5">
        {{ store.lastError }}
      </div>

      <!-- Form fields -->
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
                 placeholder="(optional)"
                 :disabled="store.isConnected" />
        </div>
        <div>
          <label class="forge-label">Password</label>
          <input v-model="form.password" class="forge-input" type="password"
                 placeholder="(optional)"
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

      <!-- Action buttons -->
      <div class="flex gap-2 mt-2">
        <button v-if="!store.isConnected"
                class="btn-primary flex-1"
                :disabled="connecting"
                @click="connect">
          {{ connecting ? 'CONNECTING…' : 'CONNECT' }}
        </button>
        <button v-else
                class="btn-danger flex-1"
                @click="disconnect">
          DISCONNECT
        </button>
      </div>

      <!-- Node metadata (when connected) -->
      <div v-if="store.isConnected" class="mt-auto">
        <div class="forge-header text-xs">Node Info</div>
        <div class="grid grid-cols-2 gap-1 mt-2">
          <div v-for="row in nodeInfo" :key="row.label" class="flex flex-col gap-0.5">
            <span class="font-display text-[10px] uppercase tracking-wider text-text-dim">{{ row.label }}</span>
            <span class="font-mono text-xs text-text-primary">{{ row.value }}</span>
          </div>
        </div>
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

const statusLedClass = computed(() => {
  if (store.isConnected) return 'led--green'
  return 'led--dim'
})

const nodeInfo = computed(() => {
  const s = store.status
  return [
    { label: 'Broker',   value: s.broker   ?? '—' },
    { label: 'Client',   value: s.clientId ?? '—' },
    { label: 'Group',    value: s.group    ?? '—' },
    { label: 'Node',     value: s.node     ?? '—' },
    { label: 'bdSeq',    value: String(s.bdSeq) },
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
