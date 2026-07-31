package server

import (
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	pathpkg "path"
	"path/filepath"
	"sort"
	"strings"
)

var errPathForbidden = errors.New("path is outside the shared directory")

// Server 文件共享服务器
type Server struct {
	dir      string // 共享目录路径
	rootPath string // 共享目录解析符号链接后的真实路径
	port     int    // 监听端口
}

// FileInfo 文件信息
type FileInfo struct {
	Name        string // 文件名
	URL         string // 浏览或下载链接
	Size        string // 文件大小（格式化后）
	SizeBytes   int64  // 文件大小（字节，用于排序）
	ModTime     string // 修改时间（格式化后）
	ModTimeUnix int64  // 修改时间（Unix 时间戳，用于排序）
	IsDir       bool   // 是否为目录
}

// Breadcrumb 路径导航项
type Breadcrumb struct {
	Name      string
	URL       string
	IsCurrent bool
}

// New 创建新的服务器实例
// dir: 要共享的目录路径
func New(dir string) (*Server, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	rootPath, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(rootPath)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("shared path is not a directory: %s", absDir)
	}

	return &Server{dir: absDir, rootPath: rootPath}, nil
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
	defer func() {
		if err := conn.Close(); err != nil {
			slog.Debug("failed to close IP detection connection", "error", err)
		}
	}()

	addr := conn.LocalAddr().(*net.UDPAddr)
	return addr.IP.String(), nil
}

// handleIndex 处理首页请求，展示文件列表
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	currentPath, dirPath, err := s.resolveSharedPath(r.URL.Query().Get("path"))
	if err != nil {
		s.writePathError(w, r, err)
		return
	}

	dirInfo, err := os.Stat(dirPath)
	if err != nil {
		s.writePathError(w, r, err)
		return
	}
	if !dirInfo.IsDir() {
		http.NotFound(w, r)
		return
	}

	// 读取目录内容
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		http.Error(w, "Failed to read directory", http.StatusInternalServerError)
		return
	}

	// 构建文件信息列表
	var files []FileInfo
	for _, entry := range entries {
		relPath := pathpkg.Join(currentPath, entry.Name())
		_, entryPath, err := s.resolveSharedPath(relPath)
		if err != nil {
			continue
		}

		info, err := os.Stat(entryPath)
		if err != nil {
			continue
		}

		isDir := info.IsDir()
		entryURL := buildDownloadURL(relPath)
		if isDir {
			entryURL = buildIndexURL(relPath, "", "")
		}

		files = append(files, FileInfo{
			Name:        entry.Name(),
			URL:         entryURL,
			Size:        formatSize(info.Size()),
			SizeBytes:   info.Size(),
			ModTime:     info.ModTime().Format("2006-01-02 15:04:05"),
			ModTimeUnix: info.ModTime().Unix(),
			IsDir:       isDir,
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
		CurrentPath: currentPath,
		Breadcrumbs: buildBreadcrumbs(currentPath),
		Files:       files,
		SortField:   sortField,
		SortOrder:   sortOrder,
		SizeSortURL: buildIndexURL(currentPath, "size", nextSortOrder(sortField, sortOrder, "size")),
		TimeSortURL: buildIndexURL(currentPath, "time", nextSortOrder(sortField, sortOrder, "time")),
	}
	if currentPath != "" {
		data.ParentURL = buildIndexURL(pathpkg.Dir(currentPath), sortField, sortOrder)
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

	relPath, filePath, err := s.resolveSharedPath(filename)
	if err != nil {
		s.writePathError(w, r, err)
		return
	}

	// 检查文件是否存在
	info, err := os.Stat(filePath)
	if err != nil {
		s.writePathError(w, r, err)
		return
	}
	if info.IsDir() {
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
		"file", relPath,
	)

	// 设置下载响应头并返回文件
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": pathpkg.Base(relPath),
	}))
	http.ServeFile(w, r, filePath)
}

func (s *Server) resolveSharedPath(rawPath string) (string, string, error) {
	if strings.ContainsRune(rawPath, '\x00') || strings.HasPrefix(rawPath, "/") {
		return "", "", errPathForbidden
	}

	cleanPath := pathpkg.Clean(rawPath)
	if cleanPath == "." {
		cleanPath = ""
	}
	if cleanPath == ".." || strings.HasPrefix(cleanPath, "../") {
		return "", "", errPathForbidden
	}

	candidate := filepath.Join(s.dir, filepath.FromSlash(cleanPath))
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", "", err
	}

	rootPath := s.rootPath
	if rootPath == "" {
		rootPath, err = filepath.EvalSymlinks(s.dir)
		if err != nil {
			return "", "", err
		}
	}

	relToRoot, err := filepath.Rel(rootPath, resolved)
	if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) || filepath.IsAbs(relToRoot) {
		return "", "", errPathForbidden
	}

	return cleanPath, resolved, nil
}

func (s *Server) writePathError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errPathForbidden):
		http.Error(w, "Forbidden", http.StatusForbidden)
	case errors.Is(err, os.ErrNotExist):
		http.NotFound(w, r)
	default:
		http.Error(w, "Failed to access path", http.StatusInternalServerError)
	}
}

func buildIndexURL(currentPath, sortField, sortOrder string) string {
	values := url.Values{}
	if currentPath != "" && currentPath != "." {
		values.Set("path", currentPath)
	}
	if sortField != "" {
		values.Set("sort", sortField)
	}
	if sortOrder != "" {
		values.Set("order", sortOrder)
	}
	if len(values) == 0 {
		return "/"
	}
	return "/?" + values.Encode()
}

func buildDownloadURL(relPath string) string {
	return "/download?" + url.Values{"file": []string{relPath}}.Encode()
}

func buildBreadcrumbs(currentPath string) []Breadcrumb {
	breadcrumbs := []Breadcrumb{{Name: "共享目录", URL: "/", IsCurrent: currentPath == ""}}
	if currentPath == "" {
		return breadcrumbs
	}

	parts := strings.Split(currentPath, "/")
	for i, part := range parts {
		path := strings.Join(parts[:i+1], "/")
		breadcrumbs = append(breadcrumbs, Breadcrumb{
			Name:      part,
			URL:       buildIndexURL(path, "", ""),
			IsCurrent: i == len(parts)-1,
		})
	}
	return breadcrumbs
}

func nextSortOrder(currentField, currentOrder, targetField string) string {
	if currentField == targetField && currentOrder == "desc" {
		return "asc"
	}
	return "desc"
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
