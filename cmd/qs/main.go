package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"qs/internal/server"
	"syscall"
)

func main() {
	// 解析命令行参数
	dir := flag.String("d", ".", "共享目录路径")
	flag.Parse()

	// 创建服务器实例
	srv, err := server.New(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// 启动服务器
	port, err := srv.Start()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// 获取本机 IP
	ip, _ := srv.GetLocalIP()

	// 打印启动信息
	fmt.Println("qs - 局域网文件共享工具")
	fmt.Printf("共享目录: %s\n", *dir)
	fmt.Printf("访问地址: http://%s:%d\n", ip, port)
	fmt.Println("按 Ctrl+C 停止服务")

	// 等待中断信号
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	fmt.Println("\n服务已停止")
}
