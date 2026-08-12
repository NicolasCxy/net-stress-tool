package app

import (
	"context"
	"crypto/tls"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Engine 压测引擎，负责调度 worker 和控制压测流程
type Engine struct {
	reqConfig *RequestConfig
	stressCfg *StressConfig
	metrics   *MetricsCollector
	client    *http.Client // 所有 Worker 共享的 HTTP 客户端

	ctx    context.Context
	cancel context.CancelFunc
	doneCh chan struct{}
	status atomic.Value // TaskStatus
	result *StressResult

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
	e.ctx, e.cancel = context.WithCancel(context.Background())
	e.doneCh = make(chan struct{})
	e.currentStage.Store(0)
	e.activeWorkers.Store(0)
	e.result = nil
	e.client = e.buildClient()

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

		// 刷出最后一个未满窗口的数据
		e.metrics.FlushWindow()

		// 测试结束，取消 context 以确保 tickLoop 退出
		e.cancel()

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

// Stop 停止压测，可安全重复调用
func (e *Engine) Stop() {
	if e.status.Load().(TaskStatus) != StatusRunning {
		return
	}
	e.status.Store(StatusStopped)
	if e.cancel != nil {
		e.cancel()
	}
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
		case <-e.ctx.Done():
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
			w := NewWorker(e.reqConfig, e.client, e.metrics, nil)
			w.Run(e.ctx, requestCh)
		}()
	}

	// 分发请求
	for i := 0; i < total; i++ {
		select {
		case requestCh <- struct{}{}:
		case <-e.ctx.Done():
			break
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

	ctx, cancel := context.WithTimeout(e.ctx, time.Duration(e.stressCfg.Duration)*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		e.activeWorkers.Add(1)
		go func() {
			defer wg.Done()
			defer e.activeWorkers.Add(-1)
			w := NewWorker(e.reqConfig, e.client, e.metrics, nil)
			w.Run(ctx, nil)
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

	for stageIdx, stage := range stages {
		e.currentStage.Store(int32(stageIdx))

		// 检查是否已被停止
		if e.ctx.Err() != nil {
			return
		}

		concurrency := stage.Concurrency
		if concurrency < 1 {
			concurrency = 1
		}

		stageCtx, stageCancel := context.WithTimeout(e.ctx, time.Duration(stage.Duration)*time.Second)

		var wg sync.WaitGroup
		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			e.activeWorkers.Add(1)
			go func() {
				defer wg.Done()
				defer e.activeWorkers.Add(-1)
				w := NewWorker(e.reqConfig, e.client, e.metrics, nil)
				w.Run(stageCtx, nil)
			}()
		}

		wg.Wait()
		stageCancel()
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

	ctx, cancel := context.WithTimeout(e.ctx, time.Duration(e.stressCfg.Duration)*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		e.activeWorkers.Add(1)
		go func() {
			defer wg.Done()
			defer e.activeWorkers.Add(-1)
			w := NewWorker(e.reqConfig, e.client, e.metrics, limiter)
			w.Run(ctx, nil)
		}()
	}

	wg.Wait()
}

// maxConcurrency 计算所有模式/阶段中的最大并发数
func (e *Engine) maxConcurrency() int {
	max := e.stressCfg.Concurrency
	for _, s := range e.stressCfg.Stages {
		if s.Concurrency > max {
			max = s.Concurrency
		}
	}
	// 恒定 QPS 模式的 worker 数
	if e.stressCfg.Mode == ModeConstantQPS {
		qpsWorkers := e.stressCfg.TargetQPS
		if qpsWorkers > 500 {
			qpsWorkers = 500
		}
		if qpsWorkers > max {
			max = qpsWorkers
		}
	}
	if max < 1 {
		max = 1
	}
	return max
}

// buildClient 创建共享的 HTTP Client 和 Transport
func (e *Engine) buildClient() *http.Client {
	concurrency := e.maxConcurrency()

	totalTimeout := time.Duration(e.reqConfig.Timeout) * time.Second
	if totalTimeout <= 0 {
		totalTimeout = 30 * time.Second
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: e.reqConfig.InsecureSkipTLS,
		},
		MaxIdleConns:        concurrency,
		MaxIdleConnsPerHost: concurrency,
		IdleConnTimeout:     90 * time.Second,
	}

	return &http.Client{
		Timeout:   totalTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
