package app

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 结构体，绑定到前端
type App struct {
	ctx        context.Context
	engine     *Engine
	lastReqCfg *RequestConfig
	lastStrCfg *StressConfig
}

// NewApp 创建应用实例
func NewApp() *App {
	return &App{}
}

// Startup Wails 启动回调
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// StartStressTest 启动压测（前端调用）
func (a *App) StartStressTest(reqConfig RequestConfig, stressCfg StressConfig) error {
	if a.engine != nil && a.engine.GetStatus() == StatusRunning {
		return fmt.Errorf("压测正在运行中，请先停止")
	}

	// 参数校验
	if reqConfig.URL == "" {
		return fmt.Errorf("URL 不能为空")
	}
	if reqConfig.Method == "" {
		reqConfig.Method = "GET"
	}

	reqCfgCopy := reqConfig
	strCfgCopy := stressCfg
	a.lastReqCfg = &reqCfgCopy
	a.lastStrCfg = &strCfgCopy

	// 清理上一轮 engine（确保旧 tickLoop 退出）
	if a.engine != nil {
		a.engine.cancel()
	}

	a.engine = NewEngine(&reqConfig, &stressCfg)

	// 设置实时数据推送回调
	a.engine.SetOnTick(func(snapshot MetricsSnapshot) {
		runtime.EventsEmit(a.ctx, "metrics_update", snapshot)
	})

	a.engine.Start()

	// 启动协程监听完成事件
	go func() {
		<-a.engine.doneCh
		status := a.engine.GetStatus()
		result := a.engine.GetResult()
		// 自动保存到历史记录（仅正常完成时）
		if status == StatusDone && result != nil && a.lastReqCfg != nil {
			a.SaveHistory(*a.lastReqCfg, *a.lastStrCfg, result)
		}
		runtime.EventsEmit(a.ctx, "test_complete", status, result)
	}()

	runtime.EventsEmit(a.ctx, "test_started")
	return nil
}

// StopStressTest 停止压测
func (a *App) StopStressTest() {
	if a.engine != nil && a.engine.GetStatus() == StatusRunning {
		a.engine.Stop()
		status := a.engine.GetStatus()
		result := a.engine.GetResult()
		runtime.EventsEmit(a.ctx, "test_complete", status, result)
	}
}

// GetStatus 获取当前压测状态
func (a *App) GetStatus() TaskStatus {
	if a.engine == nil {
		return StatusIdle
	}
	return a.engine.GetStatus()
}

// GetCurrentMetrics 获取当前指标快照
func (a *App) GetCurrentMetrics() *MetricsSnapshot {
	if a.engine == nil {
		return nil
	}
	snapshot := a.engine.GetSnapshot()
	return &snapshot
}

// GetResult 获取最终结果
func (a *App) GetResult() *StressResult {
	if a.engine == nil {
		return nil
	}
	return a.engine.GetResult()
}

// GetTimeline 获取实时时间线数据（与报告同源）
func (a *App) GetTimeline() []TimelinePoint {
	if a.engine == nil {
		return nil
	}
	return a.engine.GetTimeline()
}

// ExportJSON 导出结果为 JSON 文件
func (a *App) ExportJSON(filePath string) error {
	result := a.engine.GetResult()
	if result == nil {
		return fmt.Errorf("没有可用的压测结果")
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 序列化失败: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// ExportCSV 导出结果为 CSV 文件
func (a *App) ExportCSV(filePath string) error {
	result := a.engine.GetResult()
	if result == nil {
		return fmt.Errorf("没有可用的压测结果")
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入汇总信息
	writer.Write([]string{"指标", "值"})
	writer.Write([]string{"总请求数", fmt.Sprintf("%d", result.TotalRequests)})
	writer.Write([]string{"成功数", fmt.Sprintf("%d", result.SuccessCount)})
	writer.Write([]string{"失败数", fmt.Sprintf("%d", result.FailCount)})
	writer.Write([]string{"成功率(%)", fmt.Sprintf("%.2f", result.SuccessRate)})
	writer.Write([]string{"平均QPS", fmt.Sprintf("%.2f", result.AverageQPS)})
	writer.Write([]string{"最小延迟(ms)", fmt.Sprintf("%.2f", result.LatencyMin)})
	writer.Write([]string{"最大延迟(ms)", fmt.Sprintf("%.2f", result.LatencyMax)})
	writer.Write([]string{"平均延迟(ms)", fmt.Sprintf("%.2f", result.LatencyAvg)})
	writer.Write([]string{"P50(ms)", fmt.Sprintf("%.2f", result.LatencyP50)})
	writer.Write([]string{"P90(ms)", fmt.Sprintf("%.2f", result.LatencyP90)})
	writer.Write([]string{"P95(ms)", fmt.Sprintf("%.2f", result.LatencyP95)})
	writer.Write([]string{"P99(ms)", fmt.Sprintf("%.2f", result.LatencyP99)})
	writer.Write([]string{"总传输字节", fmt.Sprintf("%d", result.TotalBytes)})
	writer.Write([]string{""})

	// 写入延迟分布
	writer.Write([]string{"延迟分布", ""})
	writer.Write([]string{"区间", "请求数"})
	for _, h := range result.LatencyHistogram {
		writer.Write([]string{h.Bucket, fmt.Sprintf("%d", h.Count)})
	}
	writer.Write([]string{""})

	// 写入状态码分布
	writer.Write([]string{"状态码分布", ""})
	writer.Write([]string{"状态码", "请求数"})
	for _, s := range result.StatusCodes {
		writer.Write([]string{fmt.Sprintf("%d", s.StatusCode), fmt.Sprintf("%d", s.Count)})
	}
	writer.Write([]string{""})

	// 写入时间线数据
	writer.Write([]string{"时间线", "", ""})
	writer.Write([]string{"时间(s)", "QPS", "平均延迟(ms)"})
	for _, p := range result.Timeline {
		writer.Write([]string{
			fmt.Sprintf("%.1f", p.Time),
			fmt.Sprintf("%.2f", p.QPS),
			fmt.Sprintf("%.2f", p.AvgLatency),
		})
	}

	return nil
}

// SaveFileDialog 打开保存文件对话框，返回选择的文件路径
func (a *App) SaveFileDialog(defaultName string, filter string) (string, error) {
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{
				DisplayName: filter,
				Pattern:     getFilePattern(filter),
			},
		},
	})
	if err != nil {
		return "", err
	}
	if filePath == "" {
		return "", fmt.Errorf("用户取消了保存")
	}

	// 确保文件有正确的扩展名
	if filter == "JSON" && !strings.HasSuffix(filePath, ".json") {
		filePath += ".json"
	} else if filter == "CSV" && !strings.HasSuffix(filePath, ".csv") {
		filePath += ".csv"
	}

	return filePath, nil
}

func getFilePattern(filter string) string {
	switch filter {
	case "JSON":
		return "*.json"
	case "CSV":
		return "*.csv"
	default:
		return "*.*"
	}
}
