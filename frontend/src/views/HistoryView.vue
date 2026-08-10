<template>
  <div class="history-view">
    <!-- 列表视图 -->
    <div v-if="!selectedId" class="history-list-wrap">
      <div v-if="loading" class="empty-state">
        <p>加载中...</p>
      </div>
      <div v-else-if="list.length === 0" class="empty-state">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" width="48" height="48">
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
          <polyline points="14 2 14 8 20 8"></polyline>
        </svg>
        <p>暂无历史报告，完成一次压测后将自动保存</p>
      </div>
      <div v-else class="history-list">
        <div
          v-for="item in list"
          :key="item.id"
          class="history-item"
          @click="selectItem(item.id)"
        >
          <div class="item-main">
            <div class="item-header">
              <span class="method-badge" :class="'method-' + item.method.toLowerCase()">{{ item.method }}</span>
              <span class="item-url" :title="item.url">{{ item.url }}</span>
            </div>
            <div class="item-meta">
              <span class="meta-time">{{ item.createdAt }}</span>
              <span class="meta-mode">{{ modeLabel(item.mode) }}</span>
              <span class="meta-requests">{{ formatNum(item.totalRequests) }} 请求</span>
            </div>
          </div>
          <div class="item-stats">
            <div class="stat">
              <span class="stat-val">{{ item.averageQPS?.toFixed(1) }}</span>
              <span class="stat-label">QPS</span>
            </div>
            <div class="stat">
              <span class="stat-val">{{ item.latencyAvg?.toFixed(1) }}</span>
              <span class="stat-label">Avg ms</span>
            </div>
            <div class="stat">
              <span class="stat-val" :class="item.successRate >= 99 ? 'text-success' : item.successRate >= 90 ? 'text-warning' : 'text-danger'">{{ item.successRate?.toFixed(1) }}%</span>
              <span class="stat-label">成功率</span>
            </div>
          </div>
          <button class="btn-delete" @click.stop="confirmDelete(item)" title="删除">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
              <polyline points="3 6 5 6 21 6"></polyline>
              <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
            </svg>
          </button>
        </div>
      </div>
    </div>

    <!-- 详情视图 -->
    <div v-else class="history-detail">
      <div class="detail-toolbar">
        <button class="btn-back" @click="backToList">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
            <polyline points="15 18 9 12 15 6"></polyline>
          </svg>
          返回列表
        </button>
        <div class="detail-actions">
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
      </div>

      <div v-if="detailLoading" class="empty-state"><p>加载中...</p></div>

      <template v-else-if="detailRecord">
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
              <div class="row"><span class="row-label">总请求数</span><span class="row-value">{{ detailRecord.result.totalRequests }}</span></div>
              <div class="row"><span class="row-label">成功数</span><span class="row-value text-success">{{ detailRecord.result.successCount }}</span></div>
              <div class="row"><span class="row-label">失败数</span><span class="row-value text-danger">{{ detailRecord.result.failCount }}</span></div>
              <div class="row"><span class="row-label">成功率</span><span class="row-value">{{ detailRecord.result.successRate?.toFixed(2) }}%</span></div>
              <div class="row"><span class="row-label">运行时长</span><span class="row-value">{{ detailRecord.result.elapsedSeconds?.toFixed(1) }}s</span></div>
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
              <div class="row"><span class="row-label">平均 QPS</span><span class="row-value">{{ detailRecord.result.averageQPS?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">总传输字节</span><span class="row-value">{{ formatBytes(detailRecord.result.totalBytes) }}</span></div>
              <div class="row"><span class="row-label">每秒传输</span><span class="row-value">{{ formatBytes(detailRecord.result.bytesPerSecond) }}/s</span></div>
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
              <div class="row"><span class="row-label">最小</span><span class="row-value">{{ detailRecord.result.latencyMin?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">最大</span><span class="row-value">{{ detailRecord.result.latencyMax?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">平均</span><span class="row-value">{{ detailRecord.result.latencyAvg?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">P50</span><span class="row-value">{{ detailRecord.result.latencyP50?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">P90</span><span class="row-value">{{ detailRecord.result.latencyP90?.toFixed(2) }}</span></div>
              <div class="row"><span class="row-label">P95</span><span class="row-value">{{ detailRecord.result.latencyP95?.toFixed(2) }}</span></div>
              <div class="row row-highlight">
                <span class="row-label">P99</span>
                <span class="row-value text-warning">{{ detailRecord.result.latencyP99?.toFixed(2) }}</span>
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
              <div class="row" v-for="sc in detailRecord.result.statusCodes" :key="sc.statusCode">
                <span class="row-label">
                  <span class="status-dot" :class="'code-dot-' + getStatusCodeGroup(sc.statusCode)"></span>
                  {{ sc.statusCode === 0 ? '超时/网络错误' : sc.statusCode }}
                </span>
                <span class="row-value">{{ sc.count }}</span>
              </div>
              <div class="row" v-if="!detailRecord.result.statusCodes?.length">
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
            :data="detailRecord.result.latencyHistogram || []"
            x-key="bucket"
            y-key="count"
            color="#58a6ff"
          />
        </div>

        <!-- 时间线 -->
        <div v-if="detailRecord.result.timeline?.length" class="chart-section">
          <h3>QPS 时间线</h3>
          <LiveChart
            :data="detailRecord.result.timeline"
            x-key="time"
            y-key="qps"
            color="#3fb950"
            y-label="QPS"
          />
        </div>

        <div v-if="detailRecord.result.timeline?.length" class="chart-section">
          <h3>延迟时间线</h3>
          <LiveChart
            :data="detailRecord.result.timeline"
            x-key="time"
            y-key="avgLatency"
            color="#58a6ff"
            y-label="延迟"
            unit=" ms"
          />
        </div>
      </template>
    </div>

    <!-- 删除确认弹窗 -->
    <div v-if="deleteTarget" class="modal-overlay" @click.self="deleteTarget = null">
      <div class="modal-box">
        <h3>确认删除</h3>
        <p>确定要删除 {{ deleteTarget.createdAt }} 的压测报告吗？此操作不可恢复。</p>
        <div class="modal-actions">
          <button class="btn-modal btn-cancel" @click="deleteTarget = null">取消</button>
          <button class="btn-modal btn-confirm-delete" @click="doDelete">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import LiveChart from '../components/LiveChart.vue'

let ListHistory, GetHistory, DeleteHistory, ExportJSON, ExportCSV, SaveFileDialog

async function loadBindings() {
  if (window.go) {
    ListHistory = window.go.app.App.ListHistory
    GetHistory = window.go.app.App.GetHistory
    DeleteHistory = window.go.app.App.DeleteHistory
    ExportJSON = window.go.app.App.ExportJSON
    ExportCSV = window.go.app.App.ExportCSV
    SaveFileDialog = window.go.app.App.SaveFileDialog
  }
}

const loading = ref(false)
const list = ref([])
const selectedId = ref(null)
const detailLoading = ref(false)
const detailRecord = ref(null)
const deleteTarget = ref(null)

const modeMap = {
  fixed_requests: '固定请求数',
  fixed_duration: '固定时长',
  step_up: '阶梯加压',
  constant_qps: '恒定 QPS',
}

function modeLabel(mode) {
  return modeMap[mode] || mode
}

function formatNum(v) {
  if (!v) return '0'
  return Math.round(v).toLocaleString()
}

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

async function fetchList() {
  loading.value = true
  try {
    list.value = await ListHistory() || []
  } catch (e) {
    console.error('获取历史列表失败:', e)
    list.value = []
  } finally {
    loading.value = false
  }
}

async function selectItem(id) {
  selectedId.value = id
  detailLoading.value = true
  detailRecord.value = null
  try {
    detailRecord.value = await GetHistory(id)
  } catch (e) {
    console.error('获取报告详情失败:', e)
  } finally {
    detailLoading.value = false
  }
}

function backToList() {
  selectedId.value = null
  detailRecord.value = null
  fetchList() // 刷新列表（可能已删除）
}

function confirmDelete(item) {
  deleteTarget.value = item
}

async function doDelete() {
  if (!deleteTarget.value) return
  try {
    await DeleteHistory(deleteTarget.value.id)
    deleteTarget.value = null
    // 如果正在查看该条详情，返回列表
    if (selectedId.value === deleteTarget.value?.id) {
      selectedId.value = null
      detailRecord.value = null
    }
    fetchList()
  } catch (e) {
    alert('删除失败: ' + e)
  }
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

onMounted(async () => {
  await loadBindings()
  fetchList()
})
</script>

<style scoped>
.history-view {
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

.empty-state svg { color: #30363d; }
.empty-state p { font-size: 14px; }

/* 列表 */
.history-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.history-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s;
}

.history-item:hover {
  background: #1c2025;
  border-color: #484f58;
}

.item-main {
  flex: 1;
  min-width: 0;
}

.item-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.method-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.05em;
  flex-shrink: 0;
}

.method-get { background: rgba(63,185,80,0.15); color: #3fb950; }
.method-post { background: rgba(88,166,255,0.15); color: #58a6ff; }
.method-put { background: rgba(210,153,34,0.15); color: #d29922; }
.method-delete { background: rgba(248,81,73,0.15); color: #f85149; }
.method-patch { background: rgba(163,113,247,0.15); color: #a371f7; }
.method-head { background: rgba(139,148,158,0.15); color: #8b949e; }

.item-url {
  font-size: 13px;
  font-weight: 500;
  color: #e1e4e8;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-meta {
  display: flex;
  gap: 12px;
  font-size: 11px;
  color: #8b949e;
}

.item-stats {
  display: flex;
  gap: 20px;
  flex-shrink: 0;
}

.stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.stat-val {
  font-size: 14px;
  font-weight: 600;
  color: #e1e4e8;
  font-variant-numeric: tabular-nums;
}

.stat-label {
  font-size: 10px;
  color: #8b949e;
}

.btn-delete {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #484f58;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
}

.btn-delete:hover {
  background: rgba(248,81,73,0.1);
  color: #f85149;
}

/* 详情 */
.history-detail {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.detail-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.btn-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  border: 1px solid #30363d;
  border-radius: 6px;
  background: #21262d;
  color: #e1e4e8;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-back:hover {
  background: #30363d;
  border-color: #484f58;
}

.detail-actions {
  display: flex;
  gap: 8px;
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

.card-title svg { color: #58a6ff; flex-shrink: 0; }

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

.row-highlight {
  background: rgba(210, 153, 34, 0.1);
  border-radius: 4px;
  padding: 4px 6px !important;
  margin: 0 -6px;
}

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
.code-dot-timeout { background: #f85149; }

.text-success { color: #3fb950; }
.text-danger { color: #f85149; }
.text-warning { color: #d29922; font-weight: 700; }
.text-muted { color: #484f58; }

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

/* 删除弹窗 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.modal-box {
  background: #161b22;
  border: 1px solid #30363d;
  border-radius: 10px;
  padding: 24px;
  width: 360px;
  max-width: 90vw;
}

.modal-box h3 {
  font-size: 15px;
  font-weight: 600;
  color: #e1e4e8;
  margin-bottom: 10px;
}

.modal-box p {
  font-size: 13px;
  color: #8b949e;
  line-height: 1.5;
  margin-bottom: 20px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.btn-modal {
  padding: 7px 16px;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-cancel {
  background: #21262d;
  color: #e1e4e8;
  border: 1px solid #30363d;
}

.btn-cancel:hover { background: #30363d; }

.btn-confirm-delete {
  background: #da3633;
  color: #fff;
}

.btn-confirm-delete:hover { background: #f85149; }
</style>
