package app

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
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

// NewWorker 创建一个 Worker，client 由 Engine 统一创建并共享
func NewWorker(reqConfig *RequestConfig, client *http.Client, metrics *MetricsCollector, rateLimiter *RateLimiter) *Worker {
	return &Worker{
		client:      client,
		reqConfig:   reqConfig,
		metrics:     metrics,
		rateLimiter: rateLimiter,
	}
}

// Run worker 主循环，持续发送请求直到 ctx 被取消或 requestCh 耗尽
// requestCh 用于固定请求数模式，从中接收请求序号；为 nil 表示不限制请求数
func (w *Worker) Run(ctx context.Context, requestCh <-chan struct{}) {
	for {
		// 速率控制（恒定 QPS 模式）
		if w.rateLimiter != nil {
			if !w.rateLimiter.Wait(ctx) {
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
			case <-ctx.Done():
				return
			}
		} else {
			// 其他模式：检查是否应停止
			select {
			case <-ctx.Done():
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
		w.metrics.Record(0, 0, 0, false, ErrorRequestBuild)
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
		w.metrics.Record(latencyMs, 0, 0, false, classifyError(err))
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
	w.metrics.Record(latencyMs, resp.StatusCode, totalBytes, success, ErrorNone)
}

// classifyError 将网络错误分类为 ErrorType
func classifyError(err error) ErrorType {
	if err == nil {
		return ErrorNone
	}
	// context 取消（用户停止压测或超时）
	if errors.Is(err, context.Canceled) {
		return ErrorCanceled
	}
	// DNS 解析错误
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return ErrorDNS
	}
	// TLS 错误
	var tlsErr *tls.CertificateVerificationError
	if errors.As(err, &tlsErr) {
		return ErrorTLS
	}
	// 检查错误字符串中是否包含 TLS 相关关键字
	if strings.Contains(err.Error(), "tls") || strings.Contains(err.Error(), "TLS") {
		return ErrorTLS
	}
	// 连接错误（拒绝、重置等）
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return ErrorTimeout
		}
		return ErrorConnection
	}
	// 连接错误（通过 OpError 检查）
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return ErrorConnection
	}
	return ErrorUnknown
}
