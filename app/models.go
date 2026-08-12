package app

// StressMode 压测模式
type StressMode string

const (
	ModeFixedRequests StressMode = "fixed_requests" // 固定请求数
	ModeFixedDuration StressMode = "fixed_duration" // 固定时长
	ModeStepUp        StressMode = "step_up"        // 阶梯式加压
	ModeConstantQPS   StressMode = "constant_qps"   // 恒定 QPS
)

// Header 自定义请求头
type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// RequestConfig HTTP 请求配置
type RequestConfig struct {
	URL             string   `json:"url"`
	Method          string   `json:"method"`          // GET, POST, PUT, DELETE, PATCH, HEAD
	Headers         []Header `json:"headers"`         // 自定义请求头
	Body            string   `json:"body"`            // 请求体
	Timeout         int      `json:"timeout"`         // 总超时（秒），默认 30
	ConnectTimeout  int      `json:"connectTimeout"`  // 连接超时（秒），默认 10
	InsecureSkipTLS bool     `json:"insecureSkipTLS"` // 忽略 TLS 证书校验
}

// StepStage 阶梯加压的阶段配置
type StepStage struct {
	Concurrency int `json:"concurrency"` // 该阶段的并发数
	Duration    int `json:"duration"`    // 该阶段持续时间（秒）
}

// StressConfig 压测参数配置
type StressConfig struct {
	Mode          StressMode  `json:"mode"`
	Concurrency   int         `json:"concurrency"`   // 并发数（固定请求数/固定时长模式）
	TotalRequests int         `json:"totalRequests"` // 总请求数（固定请求数模式）
	Duration      int         `json:"duration"`      // 持续时间（秒，固定时长/恒定 QPS 模式）
	TargetQPS     int         `json:"targetQPS"`     // 目标 QPS（恒定 QPS 模式）
	Stages        []StepStage `json:"stages"`        // 阶梯阶段列表（阶梯式加压模式）
}

// LatencyDistribution 延迟分布
type LatencyDistribution struct {
	Bucket string `json:"bucket"` // 桶标签，如 "<10ms", "10-50ms"
	Count  int64  `json:"count"`  // 该桶内的请求数
}

// StatusCodeCount 状态码统计
type StatusCodeCount struct {
	StatusCode int   `json:"statusCode"`
	Count      int64 `json:"count"`
}

// ErrorType 网络错误分类
type ErrorType string

const (
	ErrorNone         ErrorType = ""              // 无错误
	ErrorTimeout      ErrorType = "timeout"       // 超时
	ErrorConnection   ErrorType = "connection"    // 连接拒绝/重置
	ErrorDNS          ErrorType = "dns"           // DNS 解析失败
	ErrorTLS          ErrorType = "tls"           // TLS 错误
	ErrorCanceled     ErrorType = "canceled"      // Context 取消
	ErrorRequestBuild ErrorType = "request_build" // 请求构建失败
	ErrorUnknown      ErrorType = "unknown"       // 未知错误
)

// ErrorCount 错误类型统计
type ErrorCount struct {
	Type  ErrorType `json:"type"`
	Count int64     `json:"count"`
}

// MetricsSnapshot 实时指标快照（推送给前端的数据）
type MetricsSnapshot struct {
	ElapsedSeconds float64 `json:"elapsedSeconds"` // 已运行时间（秒）

	// 请求统计
	TotalRequests int64   `json:"totalRequests"`
	SuccessCount  int64   `json:"successCount"`
	FailCount     int64   `json:"failCount"`
	SuccessRate   float64 `json:"successRate"` // 0-100

	// QPS
	CurrentQPS float64 `json:"currentQPS"` // 瞬时 QPS
	AverageQPS float64 `json:"averageQPS"` // 平均 QPS

	// 延迟（毫秒）
	LatencyMin float64 `json:"latencyMin"`
	LatencyMax float64 `json:"latencyMax"`
	LatencyAvg float64 `json:"latencyAvg"`
	LatencyP50 float64 `json:"latencyP50"`
	LatencyP90 float64 `json:"latencyP90"`
	LatencyP95 float64 `json:"latencyP95"`
	LatencyP99 float64 `json:"latencyP99"`

	// 延迟分布
	LatencyHistogram []LatencyDistribution `json:"latencyHistogram"`

	// 状态码分布
	StatusCodes []StatusCodeCount `json:"statusCodes"`

	// 错误类型分布
	Errors []ErrorCount `json:"errors"`

	// 吞吐量
	TotalBytes     int64   `json:"totalBytes"`
	BytesPerSecond float64 `json:"bytesPerSecond"`

	// 当前阶段信息（阶梯式加压模式）
	CurrentStage int `json:"currentStage"`
	TotalStages  int `json:"totalStages"`

	// 当前活跃 worker 数
	ActiveWorkers int `json:"activeWorkers"`
}

// TimelinePoint 时间线数据点（用于绘制实时曲线）
type TimelinePoint struct {
	Time       float64 `json:"time"`       // 时间点（秒）
	QPS        float64 `json:"qps"`        // 该时刻的 QPS
	AvgLatency float64 `json:"avgLatency"` // 该时刻的平均延迟（毫秒）
}

// StressResult 压测完成后的最终结果
type StressResult struct {
	MetricsSnapshot
	Timeline []TimelinePoint `json:"timeline"` // 时间线数据
}

// TaskStatus 压测任务状态
type TaskStatus string

const (
	StatusIdle    TaskStatus = "idle"    // 空闲
	StatusRunning TaskStatus = "running" // 运行中
	StatusStopped TaskStatus = "stopped" // 已停止
	StatusDone    TaskStatus = "done"    // 已完成
)
