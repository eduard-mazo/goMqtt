import { defineStore } from 'pinia'
import { ref, computed, onUnmounted } from 'vue'
function fmtTime(d: Date): string {
  const hh = d.getHours().toString().padStart(2, '0')
  const mm = d.getMinutes().toString().padStart(2, '0')
  const ss = d.getSeconds().toString().padStart(2, '0')
  const ms = d.getMilliseconds().toString().padStart(3, '0')
  return `${hh}:${mm}:${ss}.${ms}`
}

import {
  api,
  createWSClient,
  type ConnectRequest,
  type StatusResponse,
  type LogEntry,
  type MetricSnapshot,
  type StressStats,
  type BenchmarkResult,
  type WSEvent,
  type PublisherStartRequest,
} from '@/api/client'

const MAX_LOGS = 200
const MAX_METRICS_HISTORY = 80

export const useMqttStore = defineStore('mqtt', () => {
  // Connection state
  const status = ref<StatusResponse>({
    connected: false,
    bdSeq: 0,
    simRunning: false,
    stressRunning: false,
    pubRunning: false,
  })

  // Log console
  const logs = ref<LogEntry[]>([])

  // Simulation chart data
  const metricsHistory = ref<MetricSnapshot[]>([])

  // Stress test live stats
  const stressStats = ref<StressStats | null>(null)

  // Benchmark results
  const benchmarkResult = ref<BenchmarkResult | null>(null)
  const benchmarkRunning = ref(false)

  // Error message
  const lastError = ref<string | null>(null)

  // Computed helpers
  const isConnected = computed(() => status.value.connected)
  const isSimRunning = computed(() => status.value.simRunning)
  const isStressRunning = computed(() => status.value.stressRunning)
  const isPubRunning = computed(() => status.value.pubRunning)

  function handleEvent(event: WSEvent) {
    switch (event.type) {
      case 'status':
        status.value = event.payload
        break
      case 'log':
        logs.value.push(event.payload)
        if (logs.value.length > MAX_LOGS) {
          logs.value.splice(0, logs.value.length - MAX_LOGS)
        }
        break
      case 'metric_update':
        metricsHistory.value.push(event.payload)
        if (metricsHistory.value.length > MAX_METRICS_HISTORY) {
          metricsHistory.value.shift()
        }
        break
      case 'stress_stats':
        stressStats.value = event.payload
        break
      case 'benchmark_done':
        benchmarkResult.value = event.payload
        benchmarkRunning.value = false
        break
    }
  }

  // Start WebSocket connection when store is created
  const wsClient = createWSClient(handleEvent)

  // Load initial status
  api.status().then((s) => { status.value = s }).catch(() => {})

  // Cleanup on unmount (called when app is destroyed)
  onUnmounted(() => wsClient.close())

  async function connect(req: ConnectRequest) {
    lastError.value = null
    try {
      status.value = await api.connect(req)
      addLog('info', `Connected to ${req.broker}`)
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function disconnect() {
    lastError.value = null
    try {
      await api.disconnect()
      addLog('info', 'Disconnected')
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function publishSingle(type: string) {
    lastError.value = null
    try {
      await api.publishSingle(type)
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function startSimulation(cfg: Parameters<typeof api.startSimulation>[0]) {
    lastError.value = null
    metricsHistory.value = []
    try {
      await api.startSimulation(cfg)
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function stopSimulation() {
    try { await api.stopSimulation() } catch { /* ignore */ }
  }

  async function startStress(cfg: Parameters<typeof api.startStress>[0]) {
    lastError.value = null
    stressStats.value = null
    try {
      await api.startStress(cfg)
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function stopStress() {
    try { await api.stopStress() } catch { /* ignore */ }
  }

  async function runBenchmark(cfg: Parameters<typeof api.runBenchmark>[0]) {
    lastError.value = null
    benchmarkResult.value = null
    benchmarkRunning.value = true
    try {
      await api.runBenchmark(cfg)
    } catch (e) {
      lastError.value = String(e)
      benchmarkRunning.value = false
    }
  }

  async function startPublisher(req: PublisherStartRequest) {
    lastError.value = null
    metricsHistory.value = []
    try {
      await api.startPublisher(req)
    } catch (e) {
      lastError.value = String(e)
    }
  }

  async function stopPublisher() {
    try { await api.stopPublisher() } catch { /* ignore */ }
  }

  function clearLogs() {
    logs.value = []
  }

  function addLog(level: LogEntry['level'], message: string) {
    logs.value.push({
      level,
      message,
      time: fmtTime(new Date()),
    })
  }

  return {
    status, logs, metricsHistory, stressStats, benchmarkResult, benchmarkRunning, lastError,
    isConnected, isSimRunning, isStressRunning, isPubRunning,
    connect, disconnect, publishSingle,
    startSimulation, stopSimulation,
    startStress, stopStress,
    runBenchmark,
    startPublisher, stopPublisher,
    clearLogs,
  }
})
