<template>
  <div class="config-view">
    <div class="config-grid">
      <!-- 左栏：HTTP 请求配置 -->
      <div class="config-card">
        <div class="card-header header-blue">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path>
            <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path>
          </svg>
          <span>HTTP 请求配置</span>
        </div>
        <div class="card-body">
          <RequestForm v-model="requestConfig" />
        </div>
      </div>

      <!-- 右栏：压测模式 -->
      <div class="config-card">
        <div class="card-header header-amber">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"></path>
          </svg>
          <span>压测模式</span>
        </div>
        <div class="card-body">
          <ModeSelector v-model="stressConfig" />
        </div>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="action-bar">
      <button
        class="btn btn-primary"
        :disabled="status === 'running'"
        @click="handleStart"
      >
        <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14">
          <polygon points="5 3 19 12 5 21 5 3"></polygon>
        </svg>
        开始压测
      </button>
      <button
        class="btn btn-danger"
        :disabled="status !== 'running'"
        @click="handleStop"
      >
        <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14">
          <rect x="6" y="6" width="12" height="12" rx="1"></rect>
        </svg>
        停止运行
      </button>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import RequestForm from '../components/RequestForm.vue'
import ModeSelector from '../components/ModeSelector.vue'

const STORAGE_KEY = 'net_stress_tool_config'

const props = defineProps({
  status: { type: String, default: 'idle' },
})

const emit = defineEmits(['start', 'stop'])

const requestConfig = reactive({
  url: '',
  method: 'GET',
  headers: [],
  body: '',
  timeout: 30,
  connectTimeout: 10,
  insecureSkipTLS: false,
})

const stressConfig = reactive({
  mode: 'fixed_requests',
  concurrency: 10,
  totalRequests: 1000,
  duration: 30,
  targetQPS: 100,
  stages: [
    { concurrency: 10, duration: 10 },
    { concurrency: 50, duration: 10 },
    { concurrency: 100, duration: 10 },
  ],
})

// 从 localStorage 恢复配置
onMounted(() => {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved) {
      const data = JSON.parse(saved)
      if (data.request) {
        Object.assign(requestConfig, data.request)
      }
      if (data.stress) {
        Object.assign(stressConfig, data.stress)
      }
    }
  } catch (e) { /* 忽略损坏的本地存储 */ }
})

// 保存配置到 localStorage
function saveConfig() {
  try {
    const data = {
      request: { ...requestConfig, headers: requestConfig.headers.map(h => ({ ...h })) },
      stress: { ...stressConfig, stages: stressConfig.stages.map(s => ({ ...s })) },
    }
    localStorage.setItem(STORAGE_KEY, JSON.stringify(data))
  } catch (e) { /* ignore */ }
}

function handleStart() {
  if (!requestConfig.url) {
    alert('请输入目标 URL')
    return
  }
  // 保存配置
  saveConfig()
  emit('start', {
    request: { ...requestConfig, headers: [...requestConfig.headers] },
    stress: {
      ...stressConfig,
      stages: stressConfig.stages.map(s => ({ ...s })),
    },
  })
}

function handleStop() {
  emit('stop')
}

// 暴露给父组件（侧边栏触发）
defineExpose({ triggerStart: handleStart })
</script>

<style scoped>
.config-view {
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding-bottom: 70px; /* 给 sticky action-bar 留空间 */
}

.config-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.config-card {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  overflow: hidden;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid #30363d;
  background: #1c2025;
  font-size: 14px;
  font-weight: 600;
}

.card-header svg {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.header-blue {
  color: #58a6ff;
}

.header-amber {
  color: #d29922;
}

.card-body {
  padding: 20px;
}

/* 底部操作栏 */
.action-bar {
  position: sticky;
  bottom: 0;
  display: flex;
  gap: 12px;
  justify-content: center;
  padding: 16px 0;
  background: linear-gradient(transparent, #0f1117 30%);
  z-index: 10;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 32px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn svg {
  width: 14px;
  height: 14px;
}

.btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.btn:active:not(:disabled) {
  transform: scale(0.97);
}

.btn-primary {
  background: #238636;
  color: #fff;
  box-shadow: 0 2px 8px rgba(35, 134, 54, 0.3);
}

.btn-primary:hover:not(:disabled) {
  background: #2ea043;
}

.btn-danger {
  background: #da3633;
  color: #fff;
  box-shadow: 0 2px 8px rgba(218, 54, 51, 0.3);
}

.btn-danger:hover:not(:disabled) {
  background: #f85149;
}
</style>
