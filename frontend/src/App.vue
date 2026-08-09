<template>
  <div class="app-container">
    <header class="app-header">
      <h1>Net Stress Tool</h1>
      <span class="subtitle">HTTP 压力测试工具</span>
      <span class="status-badge" :class="statusClass">{{ statusText }}</span>
    </header>

    <nav class="tab-nav">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        :class="{ active: currentTab === tab.id }"
        @click="currentTab = tab.id"
      >
        {{ tab.label }}
      </button>
    </nav>

    <main class="app-main">
      <ConfigView
        v-if="currentTab === 'config'"
        :status="status"
        @start="handleStart"
        @stop="handleStop"
      />
      <LiveView
        v-else-if="currentTab === 'live'"
        :metrics="metrics"
        :timeline="timeline"
        :status="status"
      />
      <ReportView
        v-else-if="currentTab === 'report'"
        :result="result"
        :status="status"
      />
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import ConfigView from './views/ConfigView.vue'
import LiveView from './views/LiveView.vue'
import ReportView from './views/ReportView.vue'

// Wails bindings
let StartStressTest, StopStressTest, GetStatus, GetCurrentMetrics, GetResult, GetTimeline
let EventsOn, EventsOff

async function loadBindings() {
  if (window.go) {
    const app = window.go.app.App
    StartStressTest = app.StartStressTest
    StopStressTest = app.StopStressTest
    GetStatus = app.GetStatus
    GetCurrentMetrics = app.GetCurrentMetrics
    GetResult = app.GetResult
    GetTimeline = app.GetTimeline
    EventsOn = window.runtime.EventsOn
    EventsOff = window.runtime.EventsOff
  }
}

const tabs = [
  { id: 'config', label: '配置' },
  { id: 'live', label: '实时监控' },
  { id: 'report', label: '报告' },
]

const currentTab = ref('config')
const status = ref('idle')
const metrics = ref(null)
const result = ref(null)
const timeline = ref([])

let metricsTimer = null

const statusText = computed(() => {
  const map = { idle: '空闲', running: '运行中', stopped: '已停止', done: '已完成' }
  return map[status.value] || status.value
})

const statusClass = computed(() => {
  return `status-${status.value}`
})

function handleStart(config) {
  if (!StartStressTest) {
    alert('Wails 绑定未加载，请通过 wails build 或 wails dev 启动')
    return
  }
  StartStressTest(config.request, config.stress)
    .then(() => {
      status.value = 'running'
      currentTab.value = 'live'
      timeline.value = []
      result.value = null
      startMetricsPolling()
    })
    .catch(err => alert('启动失败: ' + err))
}

function handleStop() {
  if (!StopStressTest) return
  StopStressTest()
}

function startMetricsPolling() {
  stopMetricsPolling()
  metricsTimer = setInterval(async () => {
    try {
      if (GetCurrentMetrics) {
        const m = await GetCurrentMetrics()
        if (m) metrics.value = m
      }
      if (GetTimeline) {
        const tl = await GetTimeline()
        if (tl) timeline.value = tl
      }
    } catch (e) { /* ignore */ }
  }, 500)
}

function stopMetricsPolling() {
  if (metricsTimer) {
    clearInterval(metricsTimer)
    metricsTimer = null
  }
}

onMounted(async () => {
  await loadBindings()

  if (EventsOn) {
    EventsOn('test_started', () => {
      status.value = 'running'
    })

    EventsOn('metrics_update', (data) => {
      metrics.value = data
    })

    EventsOn('test_complete', (taskStatus, res) => {
      status.value = taskStatus === 'stopped' ? 'stopped' : 'done'
      result.value = res
      stopMetricsPolling()
      currentTab.value = 'report'
    })
  }
})

onUnmounted(() => {
  stopMetricsPolling()
  if (EventsOff) {
    EventsOff('test_started')
    EventsOff('metrics_update')
    EventsOff('test_complete')
  }
})
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: #0f1117;
  color: #e1e4e8;
  overflow: hidden;
}

.app-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 24px;
  background: #161b22;
  border-bottom: 1px solid #30363d;
  -webkit-app-region: drag;
}

.app-header h1 {
  font-size: 18px;
  font-weight: 600;
  color: #58a6ff;
}

.subtitle {
  font-size: 13px;
  color: #8b949e;
}

.status-badge {
  margin-left: auto;
  padding: 3px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-idle { background: #21262d; color: #8b949e; }
.status-running { background: #0d4429; color: #3fb950; animation: pulse 1.5s infinite; }
.status-stopped { background: #3d1f00; color: #d29922; }
.status-done { background: #0c2d6b; color: #58a6ff; }

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.tab-nav {
  display: flex;
  gap: 0;
  background: #161b22;
  border-bottom: 1px solid #30363d;
  padding: 0 24px;
  -webkit-app-region: drag;
}

.tab-nav button {
  padding: 10px 20px;
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  color: #8b949e;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
  -webkit-app-region: no-drag;
}

.tab-nav button:hover {
  color: #e1e4e8;
}

.tab-nav button.active {
  color: #58a6ff;
  border-bottom-color: #58a6ff;
}

.app-main {
  flex: 1;
  overflow-y: auto;
  padding: 20px 24px;
}
</style>
