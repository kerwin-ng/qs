# qs

局域网文件共享工具 - 快速将本地目录共享给同网络的其他用户下载。

## 功能

- 一键启动 HTTP 文件服务
- 随机高位端口，避免冲突
- 浏览器访问即可下载文件
- 控制台实时显示下载日志

## 安装

```bash
go build -o qs ./cmd/qs
```

## 使用

```bash
# 共享当前目录
./qs

# 共享指定目录
./qs -d /path/to/share
```

启动后会显示访问地址：
```
qs - 局域网文件共享工具
共享目录: /Users/kerwin/project
访问地址: http://192.168.1.100:52340
按 Ctrl+C 停止服务
```

## 日志

当有用户下载文件时，控制台会打印：
```
[2026-06-11 17:23:01] 192.168.1.100 downloaded: example.txt
```

## 项目结构

```
qs/
├── cmd/qs/main.go              # 入口
├── internal/server/
│   ├── server.go               # HTTP 服务器
│   └── templates.go            # HTML 模板
├── go.mod
└── README.md
```
