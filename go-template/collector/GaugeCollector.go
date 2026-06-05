package collector

import (
	"runtime"

	"github.com/prometheus/client_golang/prometheus"
)

// MemoryUsageGauge 结构体，用于管理内存使用量的监控
type MemoryUsageGauge struct {
	Zone            string
	MemoryUsageDesc *prometheus.Desc
	MemoryUsage     float64
}

// Describe 像Prometheus描述收集的指标
func (c *MemoryUsageGauge) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.MemoryUsageDesc
}

// Collect 收集指标标签并发送到Prometheus
func (c *MemoryUsageGauge) Collect(ch chan<- prometheus.Metric) {
	c.UpdateMemoryUsage()
	ch <- prometheus.MustNewConstMetric(
		c.MemoryUsageDesc,
		prometheus.GaugeValue,
		float64(c.MemoryUsage),
	)
}

// NewMemoryUsageGauge 创建一个新的MemoryUsageGauge实例
func NewMemoryUsageGauge(zone string) *MemoryUsageGauge {
	return &MemoryUsageGauge{
		Zone: zone,
		MemoryUsageDesc: prometheus.NewDesc(
			"memory_usage_bytes",
			"当前内存使用量",
			nil,
			prometheus.Labels{"zone": zone}),
	}
}

// updateMemoryUsage 是一个用于更新内存使用量的方法。
// 它通过读取运行时的内存统计信息来获取当前分配的内存量，并将其更新到MemoryUsageGauge的实例中。
func (c *MemoryUsageGauge) UpdateMemoryUsage() {
	// 获取当前内存使用状况
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	// 更新内存使用量
	c.MemoryUsage = float64(m.Alloc)
}
