package server

import (
	"html/template"
	"net/http"
)

type TemplateData struct {
	Dir   string
	Files []FileInfo
}

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>qs - 文件共享</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: #f5f5f5;
            color: #333;
            padding: 2rem;
        }
        .container { max-width: 900px; margin: 0 auto; }
        h1 {
            font-size: 1.5rem;
            margin-bottom: 0.5rem;
            color: #222;
        }
        .path {
            color: #666;
            font-size: 0.9rem;
            margin-bottom: 1.5rem;
        }
        .file-list {
            background: white;
            border-radius: 8px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .file-header, .file-item {
            display: grid;
            grid-template-columns: 1fr 100px 180px;
            padding: 0.8rem 1.2rem;
            align-items: center;
        }
        .file-header {
            background: #fafafa;
            font-weight: 600;
            font-size: 0.85rem;
            color: #666;
            border-bottom: 1px solid #eee;
        }
        .file-item {
            border-bottom: 1px solid #f0f0f0;
            transition: background 0.15s;
        }
        .file-item:last-child { border-bottom: none; }
        .file-item:hover { background: #f8f8f8; }
        .file-name a {
            color: #1a73e8;
            text-decoration: none;
        }
        .file-name a:hover { text-decoration: underline; }
        .file-name .folder { color: #fbbc04; }
        .file-size, .file-time {
            font-size: 0.85rem;
            color: #999;
        }
        .empty {
            padding: 3rem;
            text-align: center;
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>qs - 文件共享</h1>
        <p class="path">{{.Dir}}</p>
        {{if .Files}}
        <div class="file-list">
            <div class="file-header">
                <span>文件名</span>
                <span>大小</span>
                <span>修改时间</span>
            </div>
            {{range .Files}}
            <div class="file-item">
                <span class="file-name">
                    {{if .IsDir}}
                    <span class="folder">📁 {{.Name}}</span>
                    {{else}}
                    <a href="/download?file={{.Name}}">📄 {{.Name}}</a>
                    {{end}}
                </span>
                <span class="file-size">{{.Size}}</span>
                <span class="file-time">{{.ModTime}}</span>
            </div>
            {{end}}
        </div>
        {{else}}
        <div class="file-list">
            <div class="empty">目录为空</div>
        </div>
        {{end}}
    </div>
</body>
</html>`

var tmpl = template.Must(template.New("index").Parse(indexHTML))

func renderIndex(w http.ResponseWriter, data TemplateData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, data)
}
