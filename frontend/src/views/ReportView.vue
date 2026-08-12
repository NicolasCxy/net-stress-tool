<template>
  <div class="report-view">
    <div v-if="!result" class="empty-state">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" width="48" height="48">
        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
        <polyline points="14 2 14 8 20 8"></polyline>
      </svg>
      <p>{{ status === 'running' ? '压测运行中，完成后将显示报告...' : '暂无压测报告，请先执行一次压测' }}</p>
    </div>

    <template v-else>
      <!-- 导出按钮 -->
      <div class="report-toolbar">
        <button class="btn-export" @click="exportJSON">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
            <polyline points="7 10 12 15 17 10"></polyline>
            <line x1="12" y1="15" x2="12" y2="3"></line>
          </svg>
          导出 JSON
        </button>
        <button class="btn-export" @click="exportCSV">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
            <polyline points="16 18 22 12 16 6"></polyline>
            <polyline points="8 6 2 12 8 18"></polyline>
          </svg>
          导出 CSV
        </button>
      </div>

      <!-- 汇总指标 -->
      <div class="summary-grid">
        <!-- 请求统计 -->
        <div class="summary-card">
          <div class="card-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
              <line x1="8" y1="6" x2="21" y2="6"></line>
              <line x1="8" y1="12" x2="21" y2="12"></line>
              <line x1="8" y1="18" x2="21" y2="18"></line>
              <line x1="3" y1="6" x2="3.01" y2="6"></line>
              <line x1="3" y1="12" x2="3.01" y2="12"></line>
              <line x1="3" y1="18" x2="3.01" y2="18"></line>
            </svg>
            <span>请求统计</span>
          </div>
          <div class="card-rows">
            <div class="row"><span class="row-label">总请求数</span><span class="row-value">{{ result.totalRequests }}</span></div>
            <div class="row"><span class="row-label">成功数</span><span class="row-value text-success">{{ result.successCount }}</span></div>
            <div class="row"><span class="row-label">失败数</span><span class="row-value text-danger">{{ result.failCount }}</span></div>
            <div class="row"><span class="row-label">成功率</span><span class="row-value">{{ result.successRate?.toFixed(2) }}%</span></div>
            <div class="row"><span class="row-label">运行时长</span><span class="row-value">{{ result.elapsedSeconds?.toFixed(1) }}s</span></div>
          </div>
        </div>

        <!-- 吞吐量 -->
        <div class="summary-card">
          <div class="card-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
              <path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"></path>
            </svg>
            <span>吞吐量</span>
          </div>
          <div class="card-rows">
            <div class="row"><span class="row-label">平均 QPS</span><span class="row-value">{{ result.averageQPS?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">总传输字节</span><span class="row-value">{{ formatBytes(result.totalBytes) }}</span></div>
            <div class="row"><span class="row-label">每秒传输</span><span class="row-value">{{ formatBytes(result.bytesPerSecond) }}/s</span></div>
          </div>
        </div>

        <!-- 延迟统计 -->
        <div class="summary-card">
          <div class="card-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
              <circle cx="12" cy="12" r="10"></circle>
              <polyline points="12 6 12 12 16 14"></polyline>
            </svg>
            <span>延迟统计 (ms)</span>
          </div>
          <div class="card-rows">
            <div class="row"><span class="row-label">最小</span><span class="row-value">{{ result.latencyMin?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">最大</span><span class="row-value">{{ result.latencyMax?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">平均</span><span class="row-value">{{ result.latencyAvg?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">P50</span><span class="row-value">{{ result.latencyP50?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">P90</span><span class="row-value">{{ result.latencyP90?.toFixed(2) }}</span></div>
            <div class="row"><span class="row-label">P95</span><span class="row-value">{{ result.latencyP95?.toFixed(2) }}</span></div>
            <div class="row row-highlight">
              <span class="row-label">P99</span>
              <span class="row-value text-warning">{{ result.latencyP99?.toFixed(2) }}</span>
            </div>
          </div>
        </div>

        <!-- 状态码分布 -->
        <div class="summary-card">
          <div class="card-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
              <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"></path>
              <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"></path>
            </svg>
            <span>状态码分布</span>
          </div>
          <div class="card-rows">
            <div class="row" v-for="sc in result.statusCodes" :key="'sc-' + sc.statusCode">
              <span class="row-label">
                <span class="status-dot" :class="'code-dot-' + getStatusCodeGroup(sc.statusCode)"></span>
                {{ sc.statusCode === 0 ? '超时/网络错误' : sc.statusCode }}
              </span>
              <span class="row-value">{{ sc.count }}</span>
            </div>
            <template v-if="result.errors?.length">
              <div class="row" v-for="err in result.errors" :key="'err-' + err.type">
                <span class="row-label">
                  <span class="status-dot" :class="'code-dot-' + err.type"></span>
                  {{ errorTypeLabels[err.type] || err.type }}
                </span>
                <span class="row-value">{{ err.count }}</span>
              </div>
            </template>
            <div class="row" v-if="!result.statusCodes?.length && !result.errors?.length">
              <span class="row-label text-muted">无数据</span>
              <span class="row-value"></span>
            </div>
          </div>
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

function getStatusCodeGroup(code) {
  if (code === 0) return 'timeout'
  if (code >= 200 && code < 300) return '2xx'
  if (code >= 300 && code < 400) return '3xx'
  if (code >= 400 && code < 500) return '4xx'
  return '5xx'
}

const errorTypeLabels = {
  timeout: '超时',
  connection: '连接错误',
  dns: 'DNS 错误',
  tls: 'TLS 错误',
  canceled: '已取消',
  request_build: '请求构建失败',
  unknown: '未知错误',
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

/* 导出工具栏 */
.report-toolbar {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.btn-export {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border: 1px solid #30363d;
  border-radius: 6px;
  background: #21262d;
  color: #e1e4e8;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-export:hover {
  background: #30363d;
  border-color: #484f58;
}

/* 汇总卡片 */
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

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid #21262d;
}

.card-title svg {
  color: #58a6ff;
  flex-shrink: 0;
}

.card-title span {
  font-size: 12px;
  font-weight: 600;
  color: #8b949e;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.card-rows {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 0;
}

.row-label {
  color: #8b949e;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.row-value {
  text-align: right;
  font-weight: 500;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: #e1e4e8;
}

/* P99 高亮行 */
.row-highlight {
  background: rgba(210, 153, 34, 0.1);
  border-radius: 4px;
  padding: 4px 6px !important;
  margin: 0 -6px;
}

/* 状态码圆点 */
.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
  display: inline-block;
}

.code-dot-2xx { background: #3fb950; }
.code-dot-3xx { background: #58a6ff; }
.code-dot-4xx { background: #d29922; }
.code-dot-5xx { background: #f85149; }
.code-dot-timeout { background: #ff7b72; }
.code-dot-connection { background: #d2a8ff; }
.code-dot-dns { background: #f0883e; }
.code-dot-tls { background: #db6d28; }
.code-dot-canceled { background: #768390; }
.code-dot-request_build { background: #6cb6ff; }
.code-dot-unknown { background: #8b949e; }

/* 颜色类 */
.text-success { color: #3fb950; }
.text-danger { color: #f85149; }
.text-warning { color: #d29922; font-weight: 700; }
.text-muted { color: #484f58; }

/* 图表区域 */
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
