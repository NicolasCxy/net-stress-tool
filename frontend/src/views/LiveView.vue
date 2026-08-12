<template>
  <div class="live-view">
    <div v-if="!metrics" class="empty-state">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" width="48" height="48">
        <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
      </svg>
      <p>暂无压测数据，请先在"配置"页启动压测</p>
    </div>

    <template v-else>
      <!-- 状态条 -->
      <div class="status-bar" v-if="status === 'running'">
        <span class="status-pill">
          <span class="pulse-dot"></span>
          测试运行中
        </span>
        <span class="elapsed-text" v-if="metrics.elapsedSeconds">
          持续时间: {{ formatDuration(metrics.elapsedSeconds) }}
        </span>
      </div>

      <!-- 关键指标卡片 -->
      <div class="metrics-cards">
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num">{{ formatNum(metrics.currentQPS) }}</span>
          </div>
          <div class="metric-label">当前 QPS</div>
        </div>
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num">{{ formatDec(metrics.latencyAvg) }}</span>
            <span class="metric-unit">ms</span>
          </div>
          <div class="metric-label">平均延迟</div>
        </div>
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num text-danger">{{ formatDec(metrics.latencyP99) }}</span>
            <span class="metric-unit">ms</span>
          </div>
          <div class="metric-label">P99 延迟</div>
        </div>
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num text-success">{{ formatDec(metrics.successRate) }}</span>
            <span class="metric-unit">%</span>
          </div>
          <div class="metric-label">成功率</div>
        </div>
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num">{{ formatBigNum(metrics.totalRequests) }}</span>
          </div>
          <div class="metric-label">总请求数</div>
        </div>
        <div class="metric-card">
          <div class="metric-value">
            <span class="metric-num">{{ metrics.activeWorkers || 0 }}</span>
          </div>
          <div class="metric-label">活跃 Worker</div>
        </div>
      </div>

      <!-- 图表区 -->
      <div class="charts-grid">
        <div class="chart-panel">
          <h3>QPS 实时曲线</h3>
          <LiveChart
            :data="timeline"
            x-key="time"
            y-key="qps"
            color="#3fb950"
            y-label="QPS"
          />
        </div>
        <div class="chart-panel">
          <h3>延迟趋势</h3>
          <LiveChart
            :data="timeline"
            x-key="time"
            y-key="avgLatency"
            color="#58a6ff"
            y-label="延迟"
            unit=" ms"
          />
        </div>
      </div>

      <!-- 延迟分布 & 状态码 -->
      <div class="bottom-grid">
        <div class="chart-panel">
          <h3>延迟分布</h3>
          <LiveChart
            type="bar"
            :data="metrics.latencyHistogram || []"
            x-key="bucket"
            y-key="count"
            color="#58a6ff"
          />
        </div>
        <div class="chart-panel">
          <h3>状态码 / 错误分布</h3>
          <LiveChart
            type="pie"
            :data="metrics.statusCodes || []"
            :error-data="metrics.errors || []"
          />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import LiveChart from '../components/LiveChart.vue'

defineProps({
  metrics: { type: Object, default: null },
  timeline: { type: Array, default: () => [] },
  status: { type: String, default: 'idle' },
})

function formatNum(v) {
  if (!v) return '0'
  return Math.round(v).toLocaleString()
}

function formatDec(v) {
  if (!v && v !== 0) return '0'
  return Number(v).toFixed(1)
}

function formatBigNum(v) {
  if (!v) return '0'
  if (v >= 1000000) return (v / 1000000).toFixed(1) + 'M'
  if (v >= 1000) return (v / 1000).toFixed(1) + 'K'
  return String(v)
}

function formatDuration(seconds) {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  const pad = n => String(n).padStart(2, '0')
  return h > 0 ? `${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`
}
</script>

<style scoped>
.live-view {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 100%;
}

.empty-state {
  flex: 1;
  min-height: 300px;
  text-align: center;
  color: #484f58;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
}

.empty-state svg {
  color: #30363d;
}

.empty-state p {
  font-size: 14px;
}

/* 状态条 */
.status-bar {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  border-radius: 20px;
  background: rgba(63, 185, 80, 0.1);
  color: #3fb950;
  font-size: 12px;
  font-weight: 500;
}

.pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #3fb950;
  animation: dot-pulse 1.5s infinite;
}

@keyframes dot-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.elapsed-text {
  font-size: 12px;
  color: #8b949e;
}

/* 指标卡片 */
.metrics-cards {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 10px;
}

.metric-card {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 16px 8px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 96px;
}

.metric-value {
  display: flex;
  align-items: baseline;
  gap: 2px;
}

.metric-num {
  font-size: 26px;
  font-weight: 700;
  color: #e1e4e8;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.metric-unit {
  font-size: 13px;
  font-weight: 400;
  color: #8b949e;
}

.metric-label {
  font-size: 11px;
  color: #8b949e;
  margin-top: 6px;
}

.text-success { color: #3fb950; }
.text-danger { color: #f85149; }

/* 图表 */
.charts-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.bottom-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.chart-panel {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 16px;
}

.chart-panel h3 {
  font-size: 13px;
  font-weight: 500;
  color: #8b949e;
  margin-bottom: 12px;
}
</style>
