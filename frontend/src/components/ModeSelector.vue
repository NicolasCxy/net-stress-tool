<template>
  <div class="mode-selector">
    <div class="form-group">
      <label>压测模式</label>
      <div class="mode-tabs">
        <button
          v-for="m in modes"
          :key="m.id"
          :class="{ active: model.mode === m.id }"
          @click="model.mode = m.id"
        >
          {{ m.label }}
        </button>
      </div>
    </div>

    <!-- 固定请求数 -->
    <template v-if="model.mode === 'fixed_requests'">
      <div class="form-row">
        <div class="form-group">
          <label>并发数</label>
          <input type="number" v-model.number="model.concurrency" min="1" max="10000" />
        </div>
        <div class="form-group">
          <label>总请求数</label>
          <input type="number" v-model.number="model.totalRequests" min="1" max="10000000" />
        </div>
      </div>
    </template>

    <!-- 固定时长 -->
    <template v-else-if="model.mode === 'fixed_duration'">
      <div class="form-row">
        <div class="form-group">
          <label>并发数</label>
          <input type="number" v-model.number="model.concurrency" min="1" max="10000" />
        </div>
        <div class="form-group">
          <label>持续时间 (秒)</label>
          <input type="number" v-model.number="model.duration" min="1" max="3600" />
        </div>
      </div>
    </template>

    <!-- 阶梯式加压 -->
    <template v-else-if="model.mode === 'step_up'">
      <div class="stages-list">
        <div v-for="(stage, idx) in model.stages" :key="idx" class="stage-row">
          <span class="stage-label">阶段 {{ idx + 1 }}</span>
          <div class="stage-inputs">
            <div class="form-group">
              <label>并发数</label>
              <input type="number" v-model.number="stage.concurrency" min="1" />
            </div>
            <div class="form-group">
              <label>持续 (秒)</label>
              <input type="number" v-model.number="stage.duration" min="1" />
            </div>
          </div>
          <button class="btn-remove" @click="removeStage(idx)" :disabled="model.stages.length <= 1">x</button>
        </div>
      </div>
      <button class="btn-add" @click="addStage">+ 添加阶段</button>
    </template>

    <!-- 恒定 QPS -->
    <template v-else-if="model.mode === 'constant_qps'">
      <div class="form-row">
        <div class="form-group">
          <label>目标 QPS</label>
          <input type="number" v-model.number="model.targetQPS" min="1" max="100000" />
        </div>
        <div class="form-group">
          <label>持续时间 (秒)</label>
          <input type="number" v-model.number="model.duration" min="1" max="3600" />
        </div>
      </div>
    </template>

    <div class="mode-desc">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="desc-icon">
        <circle cx="12" cy="12" r="10"></circle>
        <line x1="12" y1="16" x2="12" y2="12"></line>
        <line x1="12" y1="8" x2="12.01" y2="8"></line>
      </svg>
      <div>
        <strong>{{ modeTitle }}</strong>
        <p>{{ modeDesc }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const model = defineModel({ type: Object, required: true })

const modes = [
  { id: 'fixed_requests', label: '固定请求数' },
  { id: 'fixed_duration', label: '固定时长' },
  { id: 'step_up', label: '阶梯加压' },
  { id: 'constant_qps', label: '恒定 QPS' },
]

const modeDescriptions = {
  fixed_requests: '指定总请求数和并发数，发送完毕后自动停止。',
  fixed_duration: '在指定时间内以固定并发数持续发送请求。',
  step_up: '分多个阶段逐步增加并发数，观察不同压力下的系统表现。',
  constant_qps: '设定目标 QPS，工具自动调节发送速率维持恒定吞吐。',
}

const modeTitles = {
  fixed_requests: '固定请求数模式说明',
  fixed_duration: '固定时长模式说明',
  step_up: '阶梯加压模式说明',
  constant_qps: '恒定 QPS 模式说明',
}

const modeDesc = computed(() => modeDescriptions[model.value.mode] || '')
const modeTitle = computed(() => modeTitles[model.value.mode] || '')

function addStage() {
  const last = model.value.stages[model.value.stages.length - 1]
  model.value.stages.push({
    concurrency: last ? last.concurrency * 2 : 10,
    duration: last ? last.duration : 10,
  })
}

function removeStage(idx) {
  if (model.value.stages.length > 1) {
    model.value.stages.splice(idx, 1)
  }
}
</script>

<style scoped>
.mode-selector {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.form-row {
  display: flex;
  gap: 12px;
}

label {
  font-size: 11px;
  font-weight: 600;
  color: #8b949e;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.mode-tabs {
  display: flex;
  gap: 0;
  border-bottom: 1px solid #30363d;
}

.mode-tabs button {
  flex: 1;
  padding: 10px 0;
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  color: #8b949e;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.mode-tabs button:hover:not(.active) {
  color: #e1e4e8;
}

.mode-tabs button.active {
  color: #58a6ff;
  border-bottom-color: #58a6ff;
}

input[type="number"] {
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  padding: 9px 12px;
  color: #e1e4e8;
  font-size: 13px;
  outline: none;
  width: 100%;
  transition: border-color 0.2s;
}

input:focus {
  border-color: #58a6ff;
  box-shadow: 0 0 0 1px rgba(88,166,255,0.2);
}

.stages-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.stage-row {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  padding: 10px;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
}

.stage-label {
  font-size: 11px;
  font-weight: 600;
  color: #8b949e;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  min-width: 50px;
  padding-bottom: 10px;
}

.stage-inputs {
  display: flex;
  gap: 8px;
  flex: 1;
}

.stage-inputs .form-group {
  flex: 1;
}

.btn-add, .btn-remove {
  background: none;
  border: 1px solid #30363d;
  border-radius: 6px;
  color: #8b949e;
  font-size: 12px;
  cursor: pointer;
  padding: 4px 8px;
  transition: all 0.15s;
}

.btn-add {
  align-self: flex-start;
}

.btn-add:hover { color: #58a6ff; border-color: #58a6ff; }
.btn-remove:hover:not(:disabled) { color: #f85149; border-color: #f85149; background: rgba(248,81,73,0.1); }
.btn-remove:disabled { opacity: 0.3; cursor: not-allowed; }

.mode-desc {
  display: flex;
  gap: 10px;
  padding: 12px;
  border-radius: 6px;
  background: rgba(38,43,51,0.5);
  border: 1px solid #21262d;
}

.desc-icon {
  width: 18px;
  height: 18px;
  color: #58a6ff;
  flex-shrink: 0;
  margin-top: 1px;
}

.mode-desc strong {
  font-size: 12px;
  font-weight: 600;
  color: #e1e4e8;
  display: block;
  margin-bottom: 2px;
}

.mode-desc p {
  font-size: 12px;
  color: #8b949e;
  line-height: 1.5;
}
</style>
