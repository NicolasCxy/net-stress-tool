<template>
  <div class="config-view">
    <div class="config-grid">
      <div class="config-section">
        <h2>HTTP 请求配置</h2>
        <RequestForm v-model="requestConfig" />
      </div>

      <div class="config-section">
        <h2>压测模式</h2>
        <ModeSelector v-model="stressConfig" />
      </div>
    </div>

    <div class="action-bar">
      <button
        class="btn btn-primary"
        :disabled="status === 'running'"
        @click="handleStart"
      >
        开始压测
      </button>
      <button
        class="btn btn-danger"
        :disabled="status !== 'running'"
        @click="handleStop"
      >
        停止
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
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
</script>

<style scoped>
.config-view {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.config-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.config-section {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 20px;
}

.config-section h2 {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #e1e4e8;
}

.action-bar {
  display: flex;
  gap: 12px;
  justify-content: center;
  padding-top: 10px;
}

.btn {
  padding: 10px 32px;
  border: none;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: #238636;
  color: #fff;
}

.btn-primary:hover:not(:disabled) {
  background: #2ea043;
}

.btn-danger {
  background: #da3633;
  color: #fff;
}

.btn-danger:hover:not(:disabled) {
  background: #f85149;
}
</style>
