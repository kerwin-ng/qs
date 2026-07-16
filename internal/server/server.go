package server

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
)

// Server 文件共享服务器
type Server struct {
	dir  string // 共享目录路径
	port int    // 监听端口
}

// FileInfo 文件信息
type FileInfo struct {
	Name        string // 文件名
	Size        string // 文件大小（格式化后）
	SizeBytes   int64  // 文件大小（字节，用于排序）
	ModTime     string // 修改时间（格式化后）
	ModTimeUnix int64  // 修改时间（Unix 时间戳，用于排序）
	IsDir       bool   // 是否为目录
}

// New 创建新的服务器实例
// dir: 要共享的目录路径
func New(dir string) (*Server, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	return &Server{dir: absDir}, nil
}

// Start 启动 HTTP 服务器
// 返回实际监听的端口号
func (s *Server) Start() (int, error) {
	// 使用 :0 让系统自动分配可用端口
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}

	s.port = listener.Addr().(*net.TCPAddr).Port

	// 注册路由
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/download", s.handleDownload)

	// 异步启动服务
	go func() {
		if err := http.Serve(listener, mux); err != nil {
			slog.Error("server error", "error", err)
		}
	}()

	return s.port, nil
}

// GetLocalIP 获取本机局域网 IP 地址
func (s *Server) GetLocalIP() (string, error) {
	// 通过 UDP 连接获取本机出口 IP
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "localhost", nil
	}
	defer conn.Close()

	addr := conn.LocalAddr().(*net.UDPAddr)
	return addr.IP.String(), nil
}

// handleIndex 处理首页请求，展示文件列表
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// 读取目录内容
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		http.Error(w, "Failed to read directory", http.StatusInternalServerError)
		return
	}

	// 构建文件信息列表
	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		files = append(files, FileInfo{
			Name:        entry.Name(),
			Size:        formatSize(info.Size()),
			SizeBytes:   info.Size(),
			ModTime:     info.ModTime().Format("2006-01-02 15:04:05"),
			ModTimeUnix: info.ModTime().Unix(),
			IsDir:       entry.IsDir(),
		})
	}

	// 解析排序参数
	sortField := r.URL.Query().Get("sort")
	sortOrder := r.URL.Query().Get("order")

	// 默认按修改时间降序（最新在前）
	if sortField == "" {
		sortField = "time"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	// 执行排序
	sort.SliceStable(files, func(i, j int) bool {
		// 目录始终排在文件前面
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}

		var less bool
		switch sortField {
		case "size":
			less = files[i].SizeBytes < files[j].SizeBytes
		default: // "time"
			less = files[i].ModTimeUnix < files[j].ModTimeUnix
		}

		if sortOrder == "desc" {
			return !less
		}
		return less
	})

	data := TemplateData{
		Dir:       s.dir,
		Files:     files,
		SortField: sortField,
		SortOrder: sortOrder,
	}

	renderIndex(w, data)
}

// handleDownload 处理文件下载请求
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "Missing file parameter", http.StatusBadRequest)
		return
	}

	// 安全处理：防止路径遍历攻击
	cleanName := filepath.Base(filename)
	filePath := filepath.Join(s.dir, cleanName)

	// 检查文件是否存在
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	// 获取客户端 IP 并记录下载日志
	clientIP := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		clientIP = forwarded
	}
	slog.Info("file downloaded",
		"client", clientIP,
		"file", cleanName,
	)

	// 设置下载响应头并返回文件
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", cleanName))
	http.ServeFile(w, r, filePath)
}

// formatSize 格式化文件大小为人类可读格式
func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %c", float64(bytes)/float64(div), "KMGTPE"[exp])
}
