package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// 创建一个没有任何label标签的guage标签
	temp := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "home_temperature_celsius",
		Help: "The Current Temperate in degress Celsius.",
	},
		// 两个标签名称，通过他们来分割指标
		[]string{"house", "room"},
	)

	// 在默认的注册表中注册该指标
	prometheus.MustRegister(temp)

	// 为home=ydzs 和 room=living-room 设置指标值
	// 不过需要注意如果向这两个方法传递不正确的标签数量或不正确的标签名称，这两个方法都会触发 panic。
	temp.WithLabelValues("ydzs", "living-room").Set(39)
	// 更加详细的设置
	//temp.With(prometheus.Labels{"house": "ydzs", "room": "living-room"}).Set(39)

	// 暴露指标
	http.Handle("/metrics", promhttp.Handler())
	http.ListenAndServe(":8080", nil)

}
