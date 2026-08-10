<template>
  <div class="app-layout">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <!-- 应用标题 -->
      <div class="sidebar-header">
        <div class="logo-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
          </svg>
        </div>
        <div>
          <h1 class="sidebar-title">Net Stress Tool</h1>
          <p class="sidebar-subtitle">HTTP 压力测试工具</p>
        </div>
      </div>

      <!-- 导航 -->
      <nav class="sidebar-nav">
        <a
          v-for="tab in tabs"
          :key="tab.id"
          class="nav-item"
          :class="{ active: currentTab === tab.id }"
          @click="currentTab = tab.id"
        >
          <!-- 配置：齿轮 -->
          <svg v-if="tab.id === 'config'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="3"></circle>
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
          </svg>
          <!-- 实时监控：脉搏 -->
          <svg v-else-if="tab.id === 'live'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
          </svg>
          <!-- 报告：文档 -->
          <svg v-else-if="tab.id === 'report'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
            <polyline points="14 2 14 8 20 8"></polyline>
            <line x1="16" y1="13" x2="8" y2="13"></line>
            <line x1="16" y1="17" x2="8" y2="17"></line>
            <polyline points="10 9 9 9 8 9"></polyline>
          </svg>
          <!-- 历史报告：时钟 -->
          <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"></circle>
            <polyline points="12 6 12 12 16 14"></polyline>
          </svg>
          <span>{{ tab.label }}</span>
        </a>
      </nav>

      <!-- 底部操作区 -->
      <div class="sidebar-footer">
        <button
          v-if="status === 'running'"
          class="sidebar-btn btn-stop"
          @click="handleStop"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" width="16" height="16">
            <rect x="6" y="6" width="12" height="12" rx="1"></rect>
          </svg>
          停止运行
        </button>
        <button
          v-else
          class="sidebar-btn btn-start"
          @click="triggerStart"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" width="16" height="16">
            <polygon points="5 3 19 12 5 21 5 3"></polygon>
          </svg>
          开始压测
        </button>

        <div class="sidebar-status">
          <span class="status-dot" :class="'dot-' + status"></span>
          <span>{{ statusText }}</span>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-area">
      <!-- 顶部标题栏 -->
      <header class="main-header">
        <div class="main-header-left">
          <h2 class="page-title">{{ currentPageTitle }}</h2>
          <span class="status-badge" :class="statusClass">{{ statusText }}</span>
        </div>
      </header>

      <div class="main-content">
        <ConfigView
          v-if="currentTab === 'config'"
          ref="configViewRef"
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
        <HistoryView
          v-else-if="currentTab === 'history'"
        />
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import ConfigView from './views/ConfigView.vue'
import LiveView from './views/LiveView.vue'
import ReportView from './views/ReportView.vue'
import HistoryView from './views/HistoryView.vue'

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
  { id: 'history', label: '历史报告' },
]

const currentTab = ref('config')
const status = ref('idle')
const metrics = ref(null)
const result = ref(null)
const timeline = ref([])
const configViewRef = ref(null)

let metricsTimer = null

const pageTitleMap = { config: '配置中心', live: '实时监控', report: '压测报告', history: '历史报告' }
const currentPageTitle = computed(() => pageTitleMap[currentTab.value] || '')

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

// 侧边栏开始按钮：通知 ConfigView 触发启动
function triggerStart() {
  if (configViewRef.value && configViewRef.value.triggerStart) {
    configViewRef.value.triggerStart()
  } else {
    currentTab.value = 'config'
  }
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

/* 滚动条 */
::-webkit-scrollbar { width: 6px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: #30363d; border-radius: 3px; }
::-webkit-scrollbar-thumb:hover { background: #484f58; }

/* ===== Layout ===== */
.app-layout {
  height: 100vh;
  display: flex;
  overflow: hidden;
}

/* ===== Sidebar ===== */
.sidebar {
  width: 220px;
  flex-shrink: 0;
  background: #161b22;
  border-right: 1px solid #30363d;
  display: flex;
  flex-direction: column;
  -webkit-app-region: drag;
}

.sidebar-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 16px 16px;
}

.logo-icon {
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  color: #58a6ff;
}

.logo-icon svg {
  width: 100%;
  height: 100%;
}

.sidebar-title {
  font-size: 14px;
  font-weight: 600;
  color: #e1e4e8;
  line-height: 1.3;
}

.sidebar-subtitle {
  font-size: 11px;
  color: #8b949e;
  line-height: 1.3;
  margin-top: 1px;
}

/* Nav */
.sidebar-nav {
  flex: 1;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  -webkit-app-region: no-drag;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 6px;
  color: #8b949e;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
  text-decoration: none;
  user-select: none;
}

.nav-item:hover {
  background: #21262d;
  color: #e1e4e8;
}

.nav-item.active {
  background: #21262d;
  color: #58a6ff;
}

.nav-item svg {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

/* Footer */
.sidebar-footer {
  padding: 12px;
  border-top: 1px solid #30363d;
  display: flex;
  flex-direction: column;
  gap: 10px;
  -webkit-app-region: no-drag;
}

.sidebar-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 10px 0;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  width: 100%;
}

.sidebar-btn svg {
  width: 14px;
  height: 14px;
}

.btn-start {
  background: #238636;
  color: #fff;
}

.btn-start:hover {
  background: #2ea043;
}

.btn-stop {
  background: #da3633;
  color: #fff;
}

.btn-stop:hover {
  background: #f85149;
}

.sidebar-status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: #8b949e;
  padding: 0 4px;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot-idle { background: #484f58; }
.dot-running { background: #3fb950; animation: dot-pulse 1.5s infinite; }
.dot-stopped { background: #d29922; }
.dot-done { background: #58a6ff; }

@keyframes dot-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

/* ===== Main Area ===== */
.main-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.main-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 24px;
  background: #0f1117;
  border-bottom: 1px solid #30363d;
  flex-shrink: 0;
}

.main-header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
  color: #e1e4e8;
}

.status-badge {
  padding: 2px 10px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 500;
}

.status-idle { background: #21262d; color: #8b949e; }
.status-running { background: rgba(63,185,80,0.15); color: #3fb950; }
.status-stopped { background: rgba(210,153,34,0.15); color: #d29922; }
.status-done { background: rgba(88,166,255,0.15); color: #58a6ff; }

.main-content {
  flex: 1;
  overflow-y: auto;
  padding: 20px 24px;
}
</style>
