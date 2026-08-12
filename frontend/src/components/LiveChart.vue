<template>
  <div ref="chartRef" class="live-chart"></div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted, computed } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  data: { type: Array, default: () => [] },
  type: { type: String, default: 'line' }, // line, bar, pie
  xKey: { type: String, default: '' },
  yKey: { type: String, default: '' },
  color: { type: String, default: '#58a6ff' },
  yLabel: { type: String, default: '' },
  unit: { type: String, default: '' },
  errorData: { type: Array, default: () => [] }, // 错误类型数据（仅 pie 模式）
})

const chartRef = ref(null)
let chart = null

const statusColors = {
  '2': '#3fb950',
  '3': '#58a6ff',
  '4': '#d29922',
  '5': '#f85149',
}

const errorTypeColors = {
  timeout: '#ff7b72',
  connection: '#d2a8ff',
  dns: '#f0883e',
  tls: '#db6d28',
  canceled: '#768390',
  request_build: '#6cb6ff',
  unknown: '#8b949e',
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

const option = computed(() => {
  if (props.type === 'pie') {
    return buildPieOption()
  }
  if (props.type === 'bar') {
    return buildBarOption()
  }
  return buildLineOption()
})

function buildLineOption() {
  const xData = props.data.map(d => d[props.xKey]?.toFixed?.(1) ?? d[props.xKey])
  const yData = props.data.map(d => d[props.yKey])

  return {
    grid: { top: 10, right: 16, bottom: 28, left: 50 },
    xAxis: {
      type: 'category',
      data: xData,
      axisLabel: { color: '#484f58', fontSize: 10 },
      axisLine: { lineStyle: { color: '#30363d' } },
      splitLine: { show: false },
    },
    yAxis: {
      type: 'value',
      name: props.yLabel,
      nameTextStyle: { color: '#484f58', fontSize: 10 },
      axisLabel: { color: '#484f58', fontSize: 10 },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#21262d' } },
    },
    series: [{
      type: 'line',
      data: yData,
      smooth: true,
      showSymbol: false,
      lineStyle: { color: props.color, width: 2 },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: props.color + '40' },
          { offset: 1, color: props.color + '05' },
        ]),
      },
    }],
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#161b22',
      borderColor: '#30363d',
      borderWidth: 1,
      padding: [6, 10],
      textStyle: { color: '#e1e4e8', fontSize: 12 },
      formatter: (params) => {
        const p = params[0]
        const val = typeof p.value === 'number' ? p.value.toFixed(2) : p.value
        const name = props.yLabel || p.seriesName
        return `${p.name}<br/>${p.marker}${name}: <b>${val}</b>${props.unit}`
      },
    },
    animation: false,
  }
}

function buildBarOption() {
  const xData = props.data.map(d => d[props.xKey])
  const yData = props.data.map(d => d[props.yKey])
  const total = yData.reduce((sum, v) => sum + (v || 0), 0)

  return {
    grid: { top: 10, right: 16, bottom: 28, left: 50 },
    xAxis: {
      type: 'category',
      data: xData,
      axisLabel: { color: '#8b949e', fontSize: 10 },
      axisLine: { lineStyle: { color: '#30363d' } },
    },
    yAxis: {
      type: 'value',
      axisLabel: { color: '#484f58', fontSize: 10 },
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#21262d' } },
    },
    series: [{
      type: 'bar',
      data: yData,
      itemStyle: { color: props.color, borderRadius: [4, 4, 0, 0] },
      barMaxWidth: 40,
    }],
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#161b22',
      borderColor: '#30363d',
      borderWidth: 1,
      padding: [6, 10],
      textStyle: { color: '#e1e4e8', fontSize: 12 },
      formatter: (params) => {
        const p = params[0]
        const val = p.value || 0
        const pct = total > 0 ? ((val / total) * 100).toFixed(1) : '0.0'
        return `${p.name}<br/>${p.marker}<b>${val}</b> (${pct}%)`
      },
    },
    animation: false,
  }
}

function buildPieOption() {
  // 合并状态码 + 错误类型数据
  const pieData = []

  // 状态码（排除 statusCode=0，由 errors 提供更精确的分类）
  props.data.forEach(d => {
    if (d.statusCode !== 0 && d.count > 0) {
      pieData.push({
        name: String(d.statusCode),
        value: d.count,
        itemStyle: { color: statusColors[String(d.statusCode)[0]] || '#8b949e' },
      })
    }
  })

  // 错误类型细分
  if (props.errorData && props.errorData.length > 0) {
    props.errorData.forEach(d => {
      if (d.count > 0) {
        pieData.push({
          name: errorTypeLabels[d.type] || d.type,
          value: d.count,
          itemStyle: { color: errorTypeColors[d.type] || '#8b949e' },
        })
      }
    })
  } else {
    // 没有错误类型细分时，保留 statusCode=0 作为兜底
    props.data.forEach(d => {
      if (d.statusCode === 0 && d.count > 0) {
        pieData.push({
          name: '超时/网络错误',
          value: d.count,
          itemStyle: { color: '#f85149' },
        })
      }
    })
  }

  return {
    series: [{
      type: 'pie',
      radius: ['45%', '70%'],
      center: ['50%', '55%'],
      data: pieData,
      label: {
        color: '#8b949e',
        fontSize: 11,
        formatter: '{b}: {c}',
      },
    }],
    tooltip: {
      backgroundColor: '#161b22',
      borderColor: '#30363d',
      borderWidth: 1,
      padding: [6, 10],
      textStyle: { color: '#e1e4e8', fontSize: 12 },
    },
    animation: false,
  }
}

onMounted(() => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value, null, { renderer: 'canvas' })
    chart.setOption(option.value)
  }
})

watch(option, (newOpt) => {
  if (chart) {
    chart.setOption(newOpt, { notMerge: true })
  }
}, { deep: true })

let resizeObserver = null

onMounted(() => {
  if (chartRef.value) {
    resizeObserver = new ResizeObserver(() => {
      chart?.resize()
    })
    resizeObserver.observe(chartRef.value)
  }
})

onUnmounted(() => {
  resizeObserver?.disconnect()
  chart?.dispose()
})
</script>

<style scoped>
.live-chart {
  width: 100%;
  height: 200px;
}
</style>
