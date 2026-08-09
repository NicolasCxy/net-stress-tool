<template>
  <div class="report-view">
    <div v-if="!result" class="empty-state">
      <p>{{ status === 'running' ? '压测运行中，完成后将显示报告...' : '暂无压测报告，请先执行一次压测' }}</p>
    </div>

    <template v-else>
      <div class="report-header">
        <h2>压测报告</h2>
        <div class="export-btns">
          <button class="btn btn-secondary" @click="exportJSON">导出 JSON</button>
          <button class="btn btn-secondary" @click="exportCSV">导出 CSV</button>
        </div>
      </div>

      <!-- 汇总指标 -->
      <div class="summary-grid">
        <div class="summary-card">
          <h3>请求统计</h3>
          <table class="info-table">
            <tbody>
              <tr><td>总请求数</td><td>{{ result.totalRequests }}</td></tr>
              <tr><td>成功数</td><td class="text-success">{{ result.successCount }}</td></tr>
              <tr><td>失败数</td><td class="text-danger">{{ result.failCount }}</td></tr>
              <tr><td>成功率</td><td>{{ result.successRate?.toFixed(2) }}%</td></tr>
              <tr><td>运行时长</td><td>{{ result.elapsedSeconds?.toFixed(1) }}s</td></tr>
            </tbody>
          </table>
        </div>

        <div class="summary-card">
          <h3>吞吐量</h3>
          <table class="info-table">
            <tbody>
              <tr><td>平均 QPS</td><td>{{ result.averageQPS?.toFixed(2) }}</td></tr>
              <tr><td>总传输字节</td><td>{{ formatBytes(result.totalBytes) }}</td></tr>
              <tr><td>每秒传输</td><td>{{ formatBytes(result.bytesPerSecond) }}/s</td></tr>
            </tbody>
          </table>
        </div>

        <div class="summary-card">
          <h3>延迟统计 (ms)</h3>
          <table class="info-table">
            <tbody>
              <tr><td>最小</td><td>{{ result.latencyMin?.toFixed(2) }}</td></tr>
              <tr><td>最大</td><td>{{ result.latencyMax?.toFixed(2) }}</td></tr>
              <tr><td>平均</td><td>{{ result.latencyAvg?.toFixed(2) }}</td></tr>
              <tr><td>P50</td><td>{{ result.latencyP50?.toFixed(2) }}</td></tr>
              <tr><td>P90</td><td>{{ result.latencyP90?.toFixed(2) }}</td></tr>
              <tr><td>P95</td><td>{{ result.latencyP95?.toFixed(2) }}</td></tr>
              <tr><td>P99</td><td class="text-warning">{{ result.latencyP99?.toFixed(2) }}</td></tr>
            </tbody>
          </table>
        </div>

        <div class="summary-card">
          <h3>状态码分布</h3>
          <table class="info-table">
            <tbody>
              <tr v-for="sc in result.statusCodes" :key="sc.statusCode">
                <td>
                  <span :class="getStatusCodeClass(sc.statusCode)">{{ sc.statusCode === 0 ? '超时/网络错误' : sc.statusCode }}</span>
                </td>
                <td>{{ sc.count }}</td>
              </tr>
              <tr v-if="!result.statusCodes?.length">
                <td colspan="2" class="text-muted">无数据</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 延迟分布图 -->
      <div class="chart-section">
        <h3>延迟分布</h3>
        <LiveChart
          type="bar"
          :data="result.latencyHistogram || []"
          x-key="bucket"
          y-key="count"
          color="#58a6ff"
        />
      </div>

      <!-- 时间线 -->
      <div v-if="result.timeline?.length" class="chart-section">
        <h3>QPS 时间线</h3>
        <LiveChart
          :data="result.timeline"
          x-key="time"
          y-key="qps"
          color="#3fb950"
          y-label="QPS"
        />
      </div>

      <div v-if="result.timeline?.length" class="chart-section">
        <h3>延迟时间线</h3>
        <LiveChart
          :data="result.timeline"
          x-key="time"
          y-key="avgLatency"
          color="#58a6ff"
          y-label="延迟"
          unit=" ms"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import LiveChart from '../components/LiveChart.vue'

const props = defineProps({
  result: { type: Object, default: null },
  status: { type: String, default: 'idle' },
})

let ExportJSON, ExportCSV, SaveFileDialog

async function loadBindings() {
  if (window.go) {
    ExportJSON = window.go.app.App.ExportJSON
    ExportCSV = window.go.app.App.ExportCSV
    SaveFileDialog = window.go.app.App.SaveFileDialog
  }
}
loadBindings()

function formatBytes(bytes) {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let val = bytes
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024
    i++
  }
  return val.toFixed(i === 0 ? 0 : 2) + ' ' + units[i]
}

function getStatusCodeClass(code) {
  if (code === 0) return 'code-timeout'
  if (code >= 200 && code < 300) return 'code-2xx'
  if (code >= 300 && code < 400) return 'code-3xx'
  if (code >= 400 && code < 500) return 'code-4xx'
  return 'code-5xx'
}

async function exportJSON() {
  if (!SaveFileDialog || !ExportJSON) return
  try {
    const path = await SaveFileDialog('report.json', 'JSON')
    if (path) await ExportJSON(path)
  } catch (e) {
    alert('导出失败: ' + e)
  }
}

async function exportCSV() {
  if (!SaveFileDialog || !ExportCSV) return
  try {
    const path = await SaveFileDialog('report.csv', 'CSV')
    if (path) await ExportCSV(path)
  } catch (e) {
    alert('导出失败: ' + e)
  }
}
</script>

<style scoped>
.report-view {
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

.report-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.report-header h2 {
  font-size: 18px;
  font-weight: 600;
}

.export-btns {
  display: flex;
  gap: 8px;
}

.btn {
  padding: 6px 16px;
  border: 1px solid #30363d;
  border-radius: 6px;
  background: #21262d;
  color: #e1e4e8;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn:hover {
  background: #30363d;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}

.summary-card {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 16px;
}

.summary-card h3 {
  font-size: 13px;
  font-weight: 500;
  color: #8b949e;
  margin-bottom: 12px;
}

.info-table {
  width: 100%;
  border-collapse: collapse;
}

.info-table td {
  padding: 4px 0;
  font-size: 14px;
}

.info-table tr td:first-child {
  color: #8b949e;
  width: 50%;
}

.info-table tr td:last-child {
  text-align: right;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}

.text-success { color: #3fb950; }
.text-danger { color: #f85149; }
.text-warning { color: #d29922; }
.text-muted { color: #484f58; }

.code-2xx { color: #3fb950; font-weight: 600; }
.code-3xx { color: #58a6ff; font-weight: 600; }
.code-4xx { color: #d29922; font-weight: 600; }
.code-5xx { color: #f85149; font-weight: 600; }
.code-timeout { color: #f85149; font-weight: 600; }

.chart-section {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  padding: 16px;
}

.chart-section h3 {
  font-size: 13px;
  font-weight: 500;
  color: #8b949e;
  margin-bottom: 12px;
}
</style>
