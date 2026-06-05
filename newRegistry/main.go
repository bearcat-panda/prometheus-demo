package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// 创建一个自定义的注册表
	registry := prometheus.NewRegistry()

	// 可选: 添加process和GO运行时指标到我们自定义的注册表中
	//registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	//registry.MustRegister(prometheus.NewGoCollector())

	// 创建一个简单的gauge指标
	temp := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "home_temperature_celsius",
		Help: "The current temperature in celsius",
	})

	// 使用我们自定义的注册表来注册gauge指标
	registry.MustRegister(temp)

	// 设置gauge的值为39
	temp.Set(39)

	// 如果 Registry 不为 nil，会在该注册表中额外注册一个指标 promhttp_metric_handler_errors_total，
	// 按 cause（错误原因）维度划分，
	// 用于统计抓取（scrape）过程中发生的错误。
	//http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry}))
	http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	http.ListenAndServe(":8080", nil)
}
