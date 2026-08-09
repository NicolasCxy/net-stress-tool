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
      {{ modeDesc }}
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

const modeDesc = computed(() => modeDescriptions[model.value.mode] || '')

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
  gap: 14px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-row {
  display: flex;
  gap: 12px;
}

label {
  font-size: 12px;
  color: #8b949e;
}

.mode-tabs {
  display: flex;
  gap: 0;
  border: 1px solid #30363d;
  border-radius: 6px;
  overflow: hidden;
}

.mode-tabs button {
  flex: 1;
  padding: 8px 0;
  background: #0d1117;
  border: none;
  border-right: 1px solid #30363d;
  color: #8b949e;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.mode-tabs button:last-child {
  border-right: none;
}

.mode-tabs button.active {
  background: #21262d;
  color: #58a6ff;
  font-weight: 500;
}

.mode-tabs button:hover:not(.active) {
  background: #161b22;
}

input[type="number"] {
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  padding: 8px 10px;
  color: #e1e4e8;
  font-size: 13px;
  outline: none;
  width: 100%;
}

input:focus {
  border-color: #58a6ff;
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
  padding: 8px;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
}

.stage-label {
  font-size: 12px;
  color: #8b949e;
  min-width: 50px;
  padding-bottom: 8px;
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
  border-radius: 4px;
  color: #8b949e;
  font-size: 12px;
  cursor: pointer;
  padding: 4px 8px;
}

.btn-add {
  align-self: flex-start;
}

.btn-add:hover { color: #58a6ff; border-color: #58a6ff; }
.btn-remove:hover:not(:disabled) { color: #f85149; border-color: #f85149; }
.btn-remove:disabled { opacity: 0.3; cursor: not-allowed; }

.mode-desc {
  font-size: 12px;
  color: #484f58;
  line-height: 1.5;
  padding: 8px 0;
  border-top: 1px solid #21262d;
}
</style>
