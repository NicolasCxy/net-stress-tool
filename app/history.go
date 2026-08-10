package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// HistoryEntry 历史报告条目（列表展示用）
type HistoryEntry struct {
	ID             string  `json:"id"`             // 唯一 ID（时间戳）
	URL            string  `json:"url"`            // 目标 URL
	Method         string  `json:"method"`         // HTTP 方法
	Mode           string  `json:"mode"`           // 压测模式
	TotalRequests  int64   `json:"totalRequests"`  // 总请求数
	SuccessRate    float64 `json:"successRate"`    // 成功率
	AverageQPS     float64 `json:"averageQPS"`     // 平均 QPS
	LatencyAvg     float64 `json:"latencyAvg"`     // 平均延迟
	LatencyP99     float64 `json:"latencyP99"`     // P99 延迟
	ElapsedSeconds float64 `json:"elapsedSeconds"` // 运行时长
	CreatedAt      string  `json:"createdAt"`      // 创建时间（格式化）
}

// HistoryRecord 完整历史记录（含完整结果数据）
type HistoryRecord struct {
	Entry  HistoryEntry `json:"entry"`
	Result StressResult `json:"result"`
}

// getHistoryDir 获取历史报告存储目录
func (a *App) getHistoryDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("获取用户配置目录失败: %w", err)
	}
	dir := filepath.Join(configDir, "net-stress-tool", "history")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建历史目录失败: %w", err)
	}
	return dir, nil
}

// SaveHistory 保存压测结果到历史记录
func (a *App) SaveHistory(reqConfig RequestConfig, stressCfg StressConfig, result *StressResult) (*HistoryEntry, error) {
	if result == nil {
		return nil, fmt.Errorf("没有可保存的压测结果")
	}

	dir, err := a.getHistoryDir()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	id := now.Format("20060102_150405")

	entry := HistoryEntry{
		ID:             id,
		URL:            reqConfig.URL,
		Method:         reqConfig.Method,
		Mode:           string(stressCfg.Mode),
		TotalRequests:  result.TotalRequests,
		SuccessRate:    result.SuccessRate,
		AverageQPS:     result.AverageQPS,
		LatencyAvg:     result.LatencyAvg,
		LatencyP99:     result.LatencyP99,
		ElapsedSeconds: result.ElapsedSeconds,
		CreatedAt:      now.Format("2006-01-02 15:04:05"),
	}

	record := HistoryRecord{
		Entry:  entry,
		Result: *result,
	}

	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("JSON 序列化失败: %w", err)
	}

	filePath := filepath.Join(dir, id+".json")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return nil, fmt.Errorf("写入文件失败: %w", err)
	}

	return &entry, nil
}

// ListHistory 获取历史报告列表（按时间倒序）
func (a *App) ListHistory() ([]HistoryEntry, error) {
	dir, err := a.getHistoryDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取历史目录失败: %w", err)
	}

	var list []HistoryEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}

		var record HistoryRecord
		if err := json.Unmarshal(data, &record); err != nil {
			continue
		}
		list = append(list, record.Entry)
	}

	// 按 ID 倒序（新的在前）
	sort.Slice(list, func(i, j int) bool {
		return list[i].ID > list[j].ID
	})

	return list, nil
}

// GetHistory 获取单条历史报告详情
func (a *App) GetHistory(id string) (*HistoryRecord, error) {
	dir, err := a.getHistoryDir()
	if err != nil {
		return nil, err
	}

	// 防止路径穿越
	if strings.Contains(id, "..") || strings.Contains(id, "/") || strings.Contains(id, "\\") {
		return nil, fmt.Errorf("无效的 ID")
	}

	filePath := filepath.Join(dir, id+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("未找到该历史记录")
	}

	var record HistoryRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("数据解析失败: %w", err)
	}

	return &record, nil
}

// DeleteHistory 删除单条历史报告
func (a *App) DeleteHistory(id string) error {
	dir, err := a.getHistoryDir()
	if err != nil {
		return err
	}

	// 防止路径穿越
	if strings.Contains(id, "..") || strings.Contains(id, "/") || strings.Contains(id, "\\") {
		return fmt.Errorf("无效的 ID")
	}

	filePath := filepath.Join(dir, id+".json")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("该历史记录不存在")
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("删除失败: %w", err)
	}

	return nil
}
