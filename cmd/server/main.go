package main

import (
	"fmt"
	"log"
	"net/http"
)

// healthzHandler 是处理 /healthz 路由的函数
func healthzHandler(w http.ResponseWriter, r *http.Request) {
	// 设置 HTTP 响应状态码为 200 (ok)
	w.WriteHeader(http.StatusOK)
	// 将字符串“OK” 写入响应中，返回给客户端
	fmt.Fprint(w, "OK\n")
}

func main() {
	// 1.注册路由：告诉服务器，当有人访问“/healthz”时，调用 healthzHandler 函数
	http.HandleFunc("/healthz", healthzHandler)

	// 定义要监听的端口
	port := ":8080"
	log.Printf("starting server on %s...\n", port)

	// 2.启动服务：开始监听端口并处理请求
	// 如果 ListenAndServe 返回错误（例如端口被占用），log.Fatal 会打印错误并退出程序
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
