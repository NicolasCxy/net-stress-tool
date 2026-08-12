// Package histogram 提供固定内存的在线延迟统计直方图。
// 采用 1ms 分辨率、上限 30s 的线性桶设计，
// 内存恒定 ~240KB，不随请求数量增长。
package histogram

import (
	"math"
	"sync"
)

const (
	// Res 桶分辨率（毫秒）
	Res = 1.0
	// Max 最大可统计延迟（毫秒），超出则钳制到末尾桶
	Max = 30000.0
	// NumBuckets 桶数量
	NumBuckets = int(Max / Res) // 30000
)

// Latency 固定内存在线延迟统计器。
// 桶 i 覆盖延迟范围 [i*Res, (i+1)*Res) 毫秒，
// 超过 Max 的值归入最后一个桶。
type Latency struct {
	mu      sync.Mutex
	buckets []int64
	count   int64
	min     float64
	max     float64
	sum     float64
}

// New 创建一个新的延迟统计器
func New() *Latency {
	return &Latency{
		buckets: make([]int64, NumBuckets),
		min:     math.MaxFloat64,
	}
}

// Record 记录一次延迟值（毫秒），O(1)
func (h *Latency) Record(v float64) {
	h.mu.Lock()
	h.count++
	h.sum += v
	if v < h.min {
		h.min = v
	}
	if v > h.max {
		h.max = v
	}
	idx := int(v / Res)
	if idx >= NumBuckets {
		idx = NumBuckets - 1
	}
	if idx < 0 {
		idx = 0
	}
	h.buckets[idx]++
	h.mu.Unlock()
}

// Count 返回总记录次数
func (h *Latency) Count() int64 {
	h.mu.Lock()
	c := h.count
	h.mu.Unlock()
	return c
}

// Min 返回最小延迟
func (h *Latency) Min() float64 {
	h.mu.Lock()
	v := h.min
	h.mu.Unlock()
	if v == math.MaxFloat64 {
		return 0
	}
	return v
}

// Max 返回最大延迟
func (h *Latency) Max() float64 {
	h.mu.Lock()
	v := h.max
	h.mu.Unlock()
	return v
}

// Sum 返回延迟总和
func (h *Latency) Sum() float64 {
	h.mu.Lock()
	v := h.sum
	h.mu.Unlock()
	return v
}

// Mean 返回平均延迟
func (h *Latency) Mean() float64 {
	h.mu.Lock()
	c := h.count
	s := h.sum
	h.mu.Unlock()
	if c == 0 {
		return 0
	}
	return s / float64(c)
}

// Percentile 计算百分位延迟（0-100），O(B)
//
// 在累积分布中找到目标排名所在的桶，返回该桶下界。
// 1ms 分辨率已足够精确，无需桶内插值。
func (h *Latency) Percentile(p float64) float64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.count == 0 {
		return 0
	}

	target := int64(p / 100.0 * float64(h.count))
	if target <= 0 {
		return h.min
	}
	if target >= h.count {
		return h.max
	}

	var cum int64
	for i, c := range h.buckets {
		cum += c
		if cum > target {
			return float64(i) * Res
		}
	}
	return h.max
}

// Counts 返回桶计数的快照
func (h *Latency) Counts() []int64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	result := make([]int64, NumBuckets)
	copy(result, h.buckets)
	return result
}
