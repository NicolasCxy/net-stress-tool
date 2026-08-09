package app

import (
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// safeFloat 将 NaN / Inf 转为 0，确保 JSON 可序列化
func safeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// latencyBuckets 延迟分布桶边界（毫秒）
var latencyBucketBounds = []float64{10, 50, 100, 500, 1000}
var latencyBucketLabels = []string{"<10ms", "10-50ms", "50-100ms", "100-500ms", "500ms-1s", ">1s"}

// MetricsCollector 指标收集器，线程安全
type MetricsCollector struct {
	// 原子计数器
	totalRequests atomic.Int64
	successCount  atomic.Int64
	failCount     atomic.Int64
	totalBytes    atomic.Int64

	// 延迟数据（需要锁保护）
	mu       sync.Mutex
	latencies []float64 // 所有请求的延迟（毫秒）

	// 延迟分布桶
	histogramBuckets []atomic.Int64

	// 状态码统计
	statusMu  sync.Mutex
	statusMap map[int]int64

	// 时间线数据
	timelineMu sync.Mutex
	timeline   []TimelinePoint

	// 窗口统计（用于计算瞬时 QPS）
	windowMu       sync.Mutex
	windowRequests int64
	windowBytes    int64
	windowStart    time.Time

	// 启动时间
	startTime time.Time
}

// NewMetricsCollector 创建新的指标收集器
func NewMetricsCollector() *MetricsCollector {
	mc := &MetricsCollector{
		histogramBuckets: make([]atomic.Int64, len(latencyBucketLabels)),
		statusMap:        make(map[int]int64),
		latencies:        make([]float64, 0, 10000),
		timeline:         make([]TimelinePoint, 0),
		startTime:        time.Now(),
		windowStart:      time.Now(),
	}
	return mc
}

// Record 记录一次请求的结果
func (mc *MetricsCollector) Record(latencyMs float64, statusCode int, bytes int64, success bool) {
	mc.totalRequests.Add(1)
	mc.totalBytes.Add(bytes)

	if success {
		mc.successCount.Add(1)
	} else {
		mc.failCount.Add(1)
	}

	// 记录延迟
	mc.mu.Lock()
	mc.latencies = append(mc.latencies, latencyMs)
	mc.mu.Unlock()

	// 更新延迟分布桶
	mc.addToBucket(latencyMs)

	// 更新状态码
	mc.statusMu.Lock()
	mc.statusMap[statusCode]++
	mc.statusMu.Unlock()

	// 更新窗口统计
	mc.windowMu.Lock()
	mc.windowRequests++
	mc.windowBytes += bytes
	mc.windowMu.Unlock()
}

// addToBucket 将延迟值加入对应的桶
func (mc *MetricsCollector) addToBucket(latencyMs float64) {
	for i, bound := range latencyBucketBounds {
		if latencyMs < bound {
			mc.histogramBuckets[i].Add(1)
			return
		}
	}
	// 超过最大边界，放入最后一个桶
	mc.histogramBuckets[len(mc.histogramBuckets)-1].Add(1)
}

// Snapshot 获取当前指标快照
func (mc *MetricsCollector) Snapshot(activeWorkers int, currentStage, totalStages int) MetricsSnapshot {
	elapsed := time.Since(mc.startTime).Seconds()

	total := mc.totalRequests.Load()
	success := mc.successCount.Load()
	fail := mc.failCount.Load()
	bytes := mc.totalBytes.Load()

	var successRate float64
	if total > 0 {
		successRate = float64(success) / float64(total) * 100
	}

	// 计算瞬时 QPS（基于窗口）
	mc.windowMu.Lock()
	windowElapsed := time.Since(mc.windowStart).Seconds()
	var currentQPS float64
	if windowElapsed > 0 {
		currentQPS = float64(mc.windowRequests) / windowElapsed
	}
	mc.windowMu.Unlock()

	var avgQPS float64
	if elapsed > 0 {
		avgQPS = float64(total) / elapsed
	}

	// 计算延迟百分位
	mc.mu.Lock()
	sortedLatencies := make([]float64, len(mc.latencies))
	copy(sortedLatencies, mc.latencies)
	mc.mu.Unlock()

	sort.Float64s(sortedLatencies)

	var latMin, latMax, latAvg, p50, p90, p95, p99 float64
	if len(sortedLatencies) > 0 {
		latMin = sortedLatencies[0]
		latMax = sortedLatencies[len(sortedLatencies)-1]
		sum := 0.0
		for _, v := range sortedLatencies {
			sum += v
		}
		latAvg = sum / float64(len(sortedLatencies))
		p50 = percentile(sortedLatencies, 50)
		p90 = percentile(sortedLatencies, 90)
		p95 = percentile(sortedLatencies, 95)
		p99 = percentile(sortedLatencies, 99)
	}

	// 延迟分布
	histogram := make([]LatencyDistribution, len(latencyBucketLabels))
	for i, label := range latencyBucketLabels {
		histogram[i] = LatencyDistribution{
			Bucket: label,
			Count:  mc.histogramBuckets[i].Load(),
		}
	}

	// 状态码分布
	mc.statusMu.Lock()
	statusCodes := make([]StatusCodeCount, 0, len(mc.statusMap))
	for code, count := range mc.statusMap {
		statusCodes = append(statusCodes, StatusCodeCount{
			StatusCode: code,
			Count:      count,
		})
	}
	mc.statusMu.Unlock()
	sort.Slice(statusCodes, func(i, j int) bool {
		return statusCodes[i].StatusCode < statusCodes[j].StatusCode
	})

	var bytesPerSecond float64
	if elapsed > 0 {
		bytesPerSecond = float64(bytes) / elapsed
	}

	return MetricsSnapshot{
		ElapsedSeconds:   elapsed,
		TotalRequests:    total,
		SuccessCount:     success,
		FailCount:        fail,
		SuccessRate:      successRate,
		CurrentQPS:       safeFloat(currentQPS),
		AverageQPS:       safeFloat(avgQPS),
		LatencyMin:       latMin,
		LatencyMax:       latMax,
		LatencyAvg:       latAvg,
		LatencyP50:       p50,
		LatencyP90:       p90,
		LatencyP95:       p95,
		LatencyP99:       p99,
		LatencyHistogram: histogram,
		StatusCodes:      statusCodes,
		TotalBytes:       bytes,
		BytesPerSecond:   safeFloat(bytesPerSecond),
		CurrentStage:     currentStage,
		TotalStages:      totalStages,
		ActiveWorkers:    activeWorkers,
	}
}

// FlushWindow 刷新窗口统计，并返回该窗口的 TimelinePoint
func (mc *MetricsCollector) FlushWindow() TimelinePoint {
	mc.windowMu.Lock()
	elapsed := time.Since(mc.windowStart).Seconds()
	reqs := mc.windowRequests
	mc.windowRequests = 0
	mc.windowBytes = 0
	mc.windowStart = time.Now()
	mc.windowMu.Unlock()

	var qps float64
	if elapsed > 0 {
		qps = safeFloat(float64(reqs) / elapsed)
	}

	// 计算该窗口内的平均延迟
	mc.mu.Lock()
	recentLatencies := make([]float64, len(mc.latencies))
	copy(recentLatencies, mc.latencies)
	mc.mu.Unlock()

	var avgLatency float64
	if len(recentLatencies) > 0 {
		sum := 0.0
		for _, v := range recentLatencies {
			sum += v
		}
		avgLatency = sum / float64(len(recentLatencies))
	}

	point := TimelinePoint{
		Time:       time.Since(mc.startTime).Seconds(),
		QPS:        qps,
		AvgLatency: avgLatency,
	}

	mc.timelineMu.Lock()
	mc.timeline = append(mc.timeline, point)
	mc.timelineMu.Unlock()

	return point
}

// GetTimeline 获取所有时间线数据
func (mc *MetricsCollector) GetTimeline() []TimelinePoint {
	mc.timelineMu.Lock()
	defer mc.timelineMu.Unlock()
	result := make([]TimelinePoint, len(mc.timeline))
	copy(result, mc.timeline)
	return result
}

// percentile 计算百分位数（数据必须已排序）
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := p / 100.0 * float64(len(sorted)-1)
	lower := int(idx)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	weight := idx - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}
