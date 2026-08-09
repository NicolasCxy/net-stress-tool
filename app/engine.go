package app

import (
	"sync"
	"sync/atomic"
	"time"
)

// Engine 压测引擎，负责调度 worker 和控制压测流程
type Engine struct {
	reqConfig *RequestConfig
	stressCfg *StressConfig
	metrics   *MetricsCollector

	stopCh    chan struct{}
	doneCh    chan struct{}
	status    atomic.Value // TaskStatus
	result    *StressResult

	// 活跃 worker 计数
	activeWorkers atomic.Int32

	// 阶段信息（阶梯模式）
	currentStage atomic.Int32
	totalStages  int

	// 外部回调：每次 tick 推送快照
	onTick func(MetricsSnapshot)
}

// NewEngine 创建压测引擎
func NewEngine(reqConfig *RequestConfig, stressCfg *StressConfig) *Engine {
	e := &Engine{
		reqConfig: reqConfig,
		stressCfg: stressCfg,
		metrics:   NewMetricsCollector(),
		stopCh:    make(chan struct{}),
		doneCh:    make(chan struct{}),
	}
	e.status.Store(StatusIdle)
	return e
}

// SetOnTick 设置实时数据回调（用于推送到前端）
func (e *Engine) SetOnTick(fn func(MetricsSnapshot)) {
	e.onTick = fn
}

// Start 启动压测
func (e *Engine) Start() {
	if e.status.Load().(TaskStatus) == StatusRunning {
		return
	}

	e.metrics = NewMetricsCollector()
	e.stopCh = make(chan struct{})
	e.doneCh = make(chan struct{})
	e.currentStage.Store(0)
	e.activeWorkers.Store(0)
	e.result = nil

	if len(e.stressCfg.Stages) > 0 {
		e.totalStages = len(e.stressCfg.Stages)
	}

	e.status.Store(StatusRunning)

	go func() {
		defer close(e.doneCh)

		switch e.stressCfg.Mode {
		case ModeFixedRequests:
			e.runFixedRequests()
		case ModeFixedDuration:
			e.runFixedDuration()
		case ModeStepUp:
			e.runStepUp()
		case ModeConstantQPS:
			e.runConstantQPS()
		}

		// 压测完成
		snapshot := e.metrics.Snapshot(int(e.activeWorkers.Load()), int(e.currentStage.Load()), e.totalStages)
		e.result = &StressResult{
			MetricsSnapshot: snapshot,
			Timeline:        e.metrics.GetTimeline(),
		}

		if e.status.Load().(TaskStatus) == StatusRunning {
			e.status.Store(StatusDone)
		}
	}()

	// 启动 tick 协程，定期推送数据
	go e.tickLoop()
}

// Stop 停止压测
func (e *Engine) Stop() {
	if e.status.Load().(TaskStatus) != StatusRunning {
		return
	}
	e.status.Store(StatusStopped)
	e.closeStopCh()
	<-e.doneCh // 等待所有 worker 退出
}

// GetStatus 获取当前状态
func (e *Engine) GetStatus() TaskStatus {
	return e.status.Load().(TaskStatus)
}

// GetResult 获取压测结果（完成后调用）
func (e *Engine) GetResult() *StressResult {
	return e.result
}

// GetTimeline 获取后端时间线数据（与报告使用同一数据源）
func (e *Engine) GetTimeline() []TimelinePoint {
	return e.metrics.GetTimeline()
}

// GetSnapshot 获取当前快照
func (e *Engine) GetSnapshot() MetricsSnapshot {
	return e.metrics.Snapshot(int(e.activeWorkers.Load()), int(e.currentStage.Load()), e.totalStages)
}

// tickLoop 定期推送指标快照
func (e *Engine) tickLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-e.doneCh:
			return
		case <-ticker.C:
			// 刷新时间线窗口
			e.metrics.FlushWindow()
			if e.onTick != nil {
				snapshot := e.metrics.Snapshot(int(e.activeWorkers.Load()), int(e.currentStage.Load()), e.totalStages)
				e.onTick(snapshot)
			}
		}
	}
}

// runFixedRequests 固定请求数模式
func (e *Engine) runFixedRequests() {
	total := e.stressCfg.TotalRequests
	concurrency := e.stressCfg.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}

	// 创建请求分发 channel
	requestCh := make(chan struct{}, concurrency)

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		e.activeWorkers.Add(1)
		go func() {
			defer wg.Done()
			defer e.activeWorkers.Add(-1)
			w := NewWorker(e.reqConfig, e.metrics, nil)
			w.Run(e.stopCh, requestCh)
		}()
	}

	// 分发请求
	stopped := false
	for i := 0; i < total && !stopped; i++ {
		select {
		case requestCh <- struct{}{}:
		case <-e.stopCh:
			stopped = true
		}
	}
	close(requestCh)

	wg.Wait()
}

// runFixedDuration 固定时长模式
func (e *Engine) runFixedDuration() {
	concurrency := e.stressCfg.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}

	// 设置时间到期的 stop
	timer := time.NewTimer(time.Duration(e.stressCfg.Duration) * time.Second)
	defer timer.Stop()

	go func() {
		select {
		case <-timer.C:
			e.closeStopCh()
		case <-e.doneCh:
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		e.activeWorkers.Add(1)
		go func() {
			defer wg.Done()
			defer e.activeWorkers.Add(-1)
			w := NewWorker(e.reqConfig, e.metrics, nil)
			w.Run(e.stopCh, nil)
		}()
	}

	wg.Wait()
}

// runStepUp 阶梯式加压模式
func (e *Engine) runStepUp() {
	stages := e.stressCfg.Stages
	if len(stages) == 0 {
		return
	}

	e.totalStages = len(stages)

	var prevWorkers sync.WaitGroup

	for stageIdx, stage := range stages {
		e.currentStage.Store(int32(stageIdx))

		// 检查是否已被停止
		select {
		case <-e.stopCh:
			return
		default:
		}

		concurrency := stage.Concurrency
		if concurrency < 1 {
			concurrency = 1
		}

		// 等待上一阶段 worker 退出
		prevWorkers.Wait()

		var stageDone sync.WaitGroup
		stageStop := make(chan struct{})

		// 阶段定时器
		stageTimer := time.NewTimer(time.Duration(stage.Duration) * time.Second)

		go func() {
			select {
			case <-stageTimer.C:
				close(stageStop)
			case <-e.stopCh:
				close(stageStop)
			}
		}()

		for i := 0; i < concurrency; i++ {
			stageDone.Add(1)
			e.activeWorkers.Add(1)
			go func() {
				defer stageDone.Done()
				defer e.activeWorkers.Add(-1)
				w := NewWorker(e.reqConfig, e.metrics, nil)
				w.Run(stageStop, nil)
			}()
		}

		stageDone.Wait()
		stageTimer.Stop()

		prevWorkers = stageDone
	}
}

// runConstantQPS 恒定 QPS 模式
func (e *Engine) runConstantQPS() {
	targetQPS := e.stressCfg.TargetQPS
	if targetQPS < 1 {
		targetQPS = 1
	}

	limiter := NewRateLimiter(targetQPS)

	// 使用较多 worker 以确保能跟上 QPS 节奏
	concurrency := targetQPS
	if concurrency > 500 {
		concurrency = 500
	}
	if concurrency < 10 {
		concurrency = 10
	}

	// 设置时间到期的 stop
	timer := time.NewTimer(time.Duration(e.stressCfg.Duration) * time.Second)
	defer timer.Stop()

	go func() {
		select {
		case <-timer.C:
			e.closeStopCh()
		case <-e.doneCh:
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		e.activeWorkers.Add(1)
		go func() {
			defer wg.Done()
			defer e.activeWorkers.Add(-1)
			w := NewWorker(e.reqConfig, e.metrics, limiter)
			w.Run(e.stopCh, nil)
		}()
	}

	wg.Wait()
}

// closeStopCh 安全关闭 stopCh（防止重复关闭 panic）
func (e *Engine) closeStopCh() {
	select {
	case <-e.stopCh:
		// 已关闭
	default:
		close(e.stopCh)
	}
}
