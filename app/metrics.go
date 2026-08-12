package app

import (
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"net_stress_tool/app/histogram"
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

	// 延迟统计（固定内存直方图）
	latencyHist *histogram.Latency

	// 状态码统计
	statusMu  sync.Mutex
	statusMap map[int]int64

	// 错误类型统计
	errorMu  sync.Mutex
	errorMap map[ErrorType]int64

	// 时间线数据
	timelineMu sync.Mutex
	timeline   []TimelinePoint

	// 窗口统计（用于计算瞬时 QPS 和窗口平均延迟）
	windowMu         sync.Mutex
	windowRequests   int64
	windowLatencySum float64
	windowStart      time.Time

	// 启动时间
	startTime time.Time
}

// NewMetricsCollector 创建新的指标收集器
func NewMetricsCollector() *MetricsCollector {
	mc := &MetricsCollector{
		latencyHist: histogram.New(),
		statusMap:   make(map[int]int64),
		errorMap:    make(map[ErrorType]int64),
		timeline:    make([]TimelinePoint, 0),
		startTime:   time.Now(),
		windowStart: time.Now(),
	}
	return mc
}

// Record 记录一次请求的结果
func (mc *MetricsCollector) Record(latencyMs float64, statusCode int, bytes int64, success bool, errType ErrorType) {
	mc.totalRequests.Add(1)
	mc.totalBytes.Add(bytes)

	if success {
		mc.successCount.Add(1)
	} else {
		mc.failCount.Add(1)
	}

	// 记录延迟到直方图
	mc.latencyHist.Record(latencyMs)

	// 更新状态码
	mc.statusMu.Lock()
	mc.statusMap[statusCode]++
	mc.statusMu.Unlock()

	// 更新错误类型
	if errType != ErrorNone {
		mc.errorMu.Lock()
		mc.errorMap[errType]++
		mc.errorMu.Unlock()
	}

	// 更新窗口统计
	mc.windowMu.Lock()
	mc.windowRequests++
	mc.windowLatencySum += latencyMs
	mc.windowMu.Unlock()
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

	// 瞬时 QPS：取最新 TimelinePoint 的值，确保与前端图表一致
	mc.timelineMu.Lock()
	var currentQPS float64
	if n := len(mc.timeline); n > 0 {
		currentQPS = mc.timeline[n-1].QPS
	}
	mc.timelineMu.Unlock()

	var avgQPS float64
	if elapsed > 0 {
		avgQPS = float64(total) / elapsed
	}

	// 延迟百分位（从直方图计算，O(B)）
	latMin := mc.latencyHist.Min()
	latMax := mc.latencyHist.Max()
	latAvg := mc.latencyHist.Mean()
	p50 := mc.latencyHist.Percentile(50)
	p90 := mc.latencyHist.Percentile(90)
	p95 := mc.latencyHist.Percentile(95)
	p99 := mc.latencyHist.Percentile(99)

	// 延迟分布（从直方图桶计数聚合到显示桶）
	counts := mc.latencyHist.Counts()
	histogram := make([]LatencyDistribution, len(latencyBucketLabels))
	for i, label := range latencyBucketLabels {
		var count int64
		if i < len(latencyBucketBounds) {
			// 有上界的桶：累加 [lower, upper) 范围内的计数
			lower := 0
			if i > 0 {
				lower = int(latencyBucketBounds[i-1])
			}
			upper := int(latencyBucketBounds[i])
			for j := lower; j < upper && j < len(counts); j++ {
				count += counts[j]
			}
		} else {
			// 最后一个桶（>1s）：累加 [1000, max) 范围内的计数
			for j := int(latencyBucketBounds[len(latencyBucketBounds)-1]); j < len(counts); j++ {
				count += counts[j]
			}
		}
		histogram[i] = LatencyDistribution{
			Bucket: label,
			Count:  count,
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

	// 错误类型分布
	mc.errorMu.Lock()
	errors := make([]ErrorCount, 0, len(mc.errorMap))
	for typ, count := range mc.errorMap {
		errors = append(errors, ErrorCount{Type: typ, Count: count})
	}
	mc.errorMu.Unlock()
	sort.Slice(errors, func(i, j int) bool {
		return errors[i].Type < errors[j].Type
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
		Errors:           errors,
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
	latencySum := mc.windowLatencySum
	mc.windowRequests = 0
	mc.windowLatencySum = 0
	mc.windowStart = time.Now()
	mc.windowMu.Unlock()

	var qps float64
	if elapsed > 0 {
		qps = safeFloat(float64(reqs) / elapsed)
	}

	var avgLatency float64
	if reqs > 0 {
		avgLatency = safeFloat(latencySum / float64(reqs))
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
