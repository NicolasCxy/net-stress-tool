package app

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"time"
)

// Worker HTTP 请求执行器
type Worker struct {
	client      *http.Client
	reqConfig   *RequestConfig
	metrics     *MetricsCollector
	rateLimiter *RateLimiter // 可为 nil
}

// NewWorker 创建一个新的 Worker
func NewWorker(reqConfig *RequestConfig, metrics *MetricsCollector, rateLimiter *RateLimiter) *Worker {
	connectTimeout := time.Duration(reqConfig.ConnectTimeout) * time.Second
	if connectTimeout <= 0 {
		connectTimeout = 10 * time.Second
	}

	totalTimeout := time.Duration(reqConfig.Timeout) * time.Second
	if totalTimeout <= 0 {
		totalTimeout = 30 * time.Second
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: reqConfig.InsecureSkipTLS,
		},
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 1000,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	}

	client := &http.Client{
		Timeout:   totalTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // 不跟随重定向
		},
	}

	return &Worker{
		client:      client,
		reqConfig:   reqConfig,
		metrics:     metrics,
		rateLimiter: rateLimiter,
	}
}

// Run worker 主循环，持续发送请求直到 stop channel 被关闭或达到请求数限制
// requestCh 用于固定请求数模式，从中接收请求序号；为 nil 表示不限制请求数
func (w *Worker) Run(stop <-chan struct{}, requestCh <-chan struct{}) {
	// 创建可取消的 context，用于中断进行中的 HTTP 请求
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听 stop channel，一旦关闭就取消 context
	go func() {
		<-stop
		cancel()
	}()

	for {
		// 速率控制（恒定 QPS 模式）
		if w.rateLimiter != nil {
			if !w.rateLimiter.Wait(stop) {
				return
			}
		}

		// 固定请求数模式：从 channel 获取任务
		if requestCh != nil {
			select {
			case _, ok := <-requestCh:
				if !ok {
					return // channel 已关闭，所有请求已分发
				}
			case <-stop:
				return
			}
		} else {
			// 其他模式：检查是否应停止
			select {
			case <-stop:
				return
			default:
			}
		}

		w.doRequest(ctx)
	}
}

// doRequest 执行单次 HTTP 请求并记录指标
func (w *Worker) doRequest(ctx context.Context) {
	var bodyReader io.Reader
	if w.reqConfig.Body != "" {
		bodyReader = strings.NewReader(w.reqConfig.Body)
	}

	req, err := http.NewRequestWithContext(ctx, w.reqConfig.Method, w.reqConfig.URL, bodyReader)
	if err != nil {
		w.metrics.Record(0, 0, 0, false)
		return
	}

	// 设置自定义请求头
	for _, h := range w.reqConfig.Headers {
		if h.Key != "" {
			req.Header.Set(h.Key, h.Value)
		}
	}

	start := time.Now()
	resp, err := w.client.Do(req)
	elapsed := time.Since(start)
	latencyMs := float64(elapsed.Nanoseconds()) / 1e6

	if err != nil {
		w.metrics.Record(latencyMs, 0, 0, false)
		return
	}

	// 读取并丢弃响应体，计算传输字节数
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	totalBytes := int64(len(bodyBytes)) + resp.ContentLength
	if totalBytes < 0 {
		totalBytes = int64(len(bodyBytes))
	}

	success := resp.StatusCode >= 200 && resp.StatusCode < 400
	w.metrics.Record(latencyMs, resp.StatusCode, totalBytes, success)
}
