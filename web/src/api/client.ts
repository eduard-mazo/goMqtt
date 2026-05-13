// HTTP & WebSocket client for the MQTT Forge Go API.

export interface ConnectRequest {
  broker: string
  clientId: string
  username?: string
  password?: string
  group: string
  node: string
}

export interface SimulationConfig {
  interval: string
  cycles: number
  steps: number
  noise: number
  signals?: string
}

export interface StressConfig {
  rate: number
  duration: string
}

export interface BenchmarkConfig {
  count: number
  interval: string
  concurrency?: number
}

export interface StatusResponse {
  connected: boolean
  broker?: string
  clientId?: string
  group?: string
  node?: string
  bdSeq: number
  simRunning: boolean
  stressRunning: boolean
  pubRunning: boolean
}

export interface BenchmarkResult {
  count: number
  concurrency: number
  totalMs: number
  minMs: number
  maxMs: number
  avgMs: number
  p50Ms: number
  p90Ms: number
  p95Ms: number
  p99Ms: number
  msgsPerSec: number
}

export interface StressStats {
  published: number
  failureCount: number
  rate: number
  elapsedSec: number
  totalBytes: number
  running: boolean
}

export interface MetricSnapshot {
  timestamp: number
  metrics: Record<string, number>
  seq: number
  cycle?: number
  step?: number
  unsPaths?: Record<string, string>
}

export interface PublisherStartRequest {
  mode?: 'valve' | 'uns'
  interval?: string
  intervalMs?: number
  unsFile?: string
  unsContent?: string
}

export interface LogEntry {
  level: 'info' | 'warn' | 'error'
  message: string
  time: string
}

export type WSEvent =
  | { type: 'metric_update'; payload: MetricSnapshot }
  | { type: 'stress_stats';  payload: StressStats }
  | { type: 'benchmark_done'; payload: BenchmarkResult }
  | { type: 'log';           payload: LogEntry }
  | { type: 'status';        payload: StatusResponse }

async function post<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const json = await res.json()
  if (!json.success) throw new Error(json.message ?? 'API error')
  return json.data as T
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path)
  const json = await res.json()
  if (!json.success) throw new Error(json.message ?? 'API error')
  return json.data as T
}

export const api = {
  status:           () => get<StatusResponse>('/api/status'),
  connect:          (req: ConnectRequest) => post<StatusResponse>('/api/connect', req),
  disconnect:       () => post<void>('/api/disconnect'),
  publishSingle:    (type: string) => post<void>('/api/message/single', { type }),
  startSimulation:  (cfg: SimulationConfig) => post<void>('/api/simulation/start', cfg),
  stopSimulation:   () => post<void>('/api/simulation/stop'),
  startStress:      (cfg: StressConfig) => post<void>('/api/stress/start', cfg),
  stopStress:       () => post<void>('/api/stress/stop'),
  runBenchmark:     (cfg: BenchmarkConfig) => post<{ status: string }>('/api/benchmark/run', cfg),
  startPublisher:   (req: PublisherStartRequest) => post<void>('/api/publisher/start', req),
  stopPublisher:    () => post<void>('/api/publisher/stop'),
}

// WebSocket connection with automatic reconnect.
export function createWSClient(onEvent: (e: WSEvent) => void): { close: () => void } {
  let ws: WebSocket | null = null
  let closed = false
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null

  function connect() {
    if (closed) return
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    ws = new WebSocket(`${proto}//${location.host}/ws`)

    ws.onmessage = (ev) => {
      try {
        const event = JSON.parse(ev.data) as WSEvent
        onEvent(event)
      } catch {
        // ignore malformed frames
      }
    }

    ws.onclose = () => {
      if (!closed) {
        reconnectTimer = setTimeout(connect, 2000)
      }
    }

    ws.onerror = () => ws?.close()
  }

  connect()

  return {
    close() {
      closed = true
      if (reconnectTimer) clearTimeout(reconnectTimer)
      ws?.close()
    },
  }
}
