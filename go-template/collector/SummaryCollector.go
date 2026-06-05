package collector

import "github.com/prometheus/client_golang/prometheus"

// CPULoadSummary结构体，用于管理CPU负载的摘要指标
type CPULoadSummary struct {
	Summary prometheus.Summary
}

// NewCPULoadSummary函数，用于创建一个新的CPULoadSummary实例
func NewCPULoadSummary(zone string) *CPULoadSummary {
	summary := prometheus.NewSummary(prometheus.SummaryOpts{
		Name: "cpu_load_summary",
		Help: "cpu负载摘要",
		Objectives: map[float64]float64{
			// 定义摘要的分位数和允许的误差
			0.5:  0.05,
			0.9:  0.01,
			0.99: 0.001,
		},
		ConstLabels: prometheus.Labels{"zone": zone},
	})
	return &CPULoadSummary{Summary: summary}
}

// Describe方法，用于描述指标
func (c *CPULoadSummary) Describe(ch chan<- *prometheus.Desc) {
	c.Summary.Describe(ch)
}

// Collect方法，用于收集指标
func (c *CPULoadSummary) Collect(ch chan<- prometheus.Metric) {
	c.Summary.Collect(ch)
}

// RecordCPULoad 记录CPU负载
func (c *CPULoadSummary) RecordCPULoad(load float64) {
	c.Summary.Observe(load)
}
