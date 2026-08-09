<template>
  <div class="live-view">
    <div v-if="!metrics" class="empty-state">
      <p>暂无压测数据，请先在"配置"页启动压测</p>
    </div>

    <template v-else>
      <!-- 关键指标卡片 -->
      <div class="metrics-cards">
        <div class="card">
          <div class="card-value">{{ metrics.currentQPS?.toFixed(0) || 0 }}</div>
          <div class="card-label">当前 QPS</div>
        </div>
        <div class="card">
          <div class="card-value">{{ metrics.latencyAvg?.toFixed(1) || 0 }}<small>ms</small></div>
          <div class="card-label">平均延迟</div>
        </div>
        <div class="card">
          <div class="card-value">{{ metrics.latencyP99?.toFixed(1) || 0 }}<small>ms</small></div>
          <div class="card-label">P99 延迟</div>
        </div>
        <div class="card">
          <div class="card-value">{{ metrics.successRate?.toFixed(1) || 0 }}<small>%</small></div>
          <div class="card-label">成功率</div>
        </div>
        <div class="card">
          <div class="card-value">{{ metrics.totalRequests || 0 }}</div>
          <div class="card-label">总请求数</div>
        </div>
        <div class="card">
          <div class="card-value">{{ metrics.activeWorkers || 0 }}</div>
          <div class="card-label">活跃 Worker</div>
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
            color="#8b949e"
          />
        </div>
        <div class="chart-panel">
          <h3>状态码分布</h3>
          <LiveChart
            type="pie"
            :data="metrics.statusCodes || []"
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



</script>

<style scoped>
.live-view {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.empty-state {
  text-align: center;
  padding: 60px 0;
  color: #8b949e;
  font-size: 15px;
}

.metrics-cards {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 12px;
}

.card {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
}

.card-value {
  font-size: 28px;
  font-weight: 700;
  color: #e1e4e8;
}

.card-value small {
  font-size: 14px;
  font-weight: 400;
  color: #8b949e;
  margin-left: 2px;
}

.card-label {
  font-size: 12px;
  color: #8b949e;
  margin-top: 4px;
}

.charts-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.bottom-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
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
