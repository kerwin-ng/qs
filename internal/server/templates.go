package server

import (
	"html/template"
	"net/http"
)

type TemplateData struct {
	CurrentPath string
	ParentURL   string
	Breadcrumbs []Breadcrumb
	Files       []FileInfo
	SortField   string
	SortOrder   string
	SizeSortURL string
	TimeSortURL string
}

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>qs - 文件共享</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }

        :root {
            --bg: #f5f5f5;
            --card-bg: #fff;
            --text: #333;
            --text-strong: #222;
            --text-muted: #666;
            --text-light: #999;
            --border: #eee;
            --border-light: #f0f0f0;
            --header-bg: #fafafa;
            --hover-bg: #f8f8f8;
            --link: #1a73e8;
            --input-border: #e0e0e0;
            --input-bg: #fff;
            --input-focus-ring: rgba(26,115,232,0.1);
            --sort-link: #666;
            --sort-link-hover: #333;
            --sort-link-active: #1a73e8;
            --search-icon: #bbb;
            --shadow: rgba(0,0,0,0.1);
        }

        @media (prefers-color-scheme: dark) {
            :root {
                --bg: #121212;
                --card-bg: #1e1e1e;
                --text: #e0e0e0;
                --text-strong: #f0f0f0;
                --text-muted: #aaa;
                --text-light: #888;
                --border: #333;
                --border-light: #2a2a2a;
                --header-bg: #2a2a2a;
                --hover-bg: #2a2a2a;
                --link: #66b0ff;
                --input-border: #444;
                --input-bg: #2a2a2a;
                --input-focus-ring: rgba(102,176,255,0.15);
                --sort-link: #888;
                --sort-link-hover: #ccc;
                --sort-link-active: #66b0ff;
                --search-icon: #888;
                --shadow: rgba(0,0,0,0.3);
            }
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: var(--bg);
            color: var(--text);
            padding: 2rem;
        }
        .container { max-width: 900px; margin: 0 auto; }
        h1 {
            font-size: 1.5rem;
            margin-bottom: 0.5rem;
            color: var(--text-strong);
        }
        .path {
            display: flex;
            align-items: center;
            flex-wrap: wrap;
            gap: 0.35rem;
            color: var(--text-muted);
            font-size: 0.9rem;
            margin-bottom: 1.5rem;
        }
        .path a {
            color: var(--link);
            text-decoration: none;
        }
        .path a:hover { text-decoration: underline; }
        .path-separator { color: var(--text-light); }
        .parent-link {
            display: inline-flex;
            align-items: center;
            gap: 0.25rem;
            margin-bottom: 0.75rem;
            color: var(--link);
            font-size: 0.9rem;
            text-decoration: none;
        }
        .parent-link:hover { text-decoration: underline; }
        .file-list {
            background: var(--card-bg);
            border-radius: 8px;
            box-shadow: 0 1px 3px var(--shadow);
            overflow: hidden;
        }
        .file-header, .file-item {
            display: grid;
            grid-template-columns: 1fr 100px 180px;
            padding: 0.8rem 1.2rem;
            align-items: center;
        }
        .file-header {
            background: var(--header-bg);
            font-weight: 600;
            font-size: 0.85rem;
            color: var(--text-muted);
            border-bottom: 1px solid var(--border);
        }
        .file-item {
            border-bottom: 1px solid var(--border-light);
            transition: background 0.15s;
        }
        .file-item:last-child { border-bottom: none; }
        .file-item:hover { background: var(--hover-bg); }
        .file-name {
            display: flex;
            align-items: center;
            gap: 6px;
        }
        .file-name a {
            color: var(--link);
            text-decoration: none;
        }
        .file-name a:hover { text-decoration: underline; }
        .file-name .folder { color: #fbbc04; }
        .file-icon {
            width: 16px;
            height: 16px;
            flex-shrink: 0;
        }
        .file-size, .file-time {
            font-size: 0.85rem;
            color: var(--text-light);
        }
        .empty {
            padding: 3rem;
            text-align: center;
            color: var(--text-light);
        }
        .sort-link {
            color: var(--sort-link);
            text-decoration: none;
        }
        .sort-link:hover {
            color: var(--sort-link-hover);
        }
        .sort-link.active {
            color: var(--sort-link-active);
        }
        .search-box {
            position: relative;
            flex: 1;
            margin-bottom: 0;
        }
        .toolbar {
            display: flex;
            align-items: center;
            gap: 0.5rem;
            margin-bottom: 1rem;
        }
        .refresh-btn {
            display: flex;
            align-items: center;
            gap: 0.35rem;
            padding: 0.55rem 0.85rem;
            border: 1px solid var(--input-border);
            border-radius: 8px;
            background: var(--card-bg);
            color: var(--text-muted);
            font-size: 0.85rem;
            cursor: pointer;
            transition: all 0.2s;
            white-space: nowrap;
            font-family: inherit;
            line-height: 1;
            user-select: none;
        }
        .refresh-btn:hover {
            border-color: var(--link);
            color: var(--text);
        }
        .refresh-btn.active {
            border-color: var(--link);
            color: var(--link);
        }
        .refresh-dot {
            width: 7px;
            height: 7px;
            border-radius: 50%;
            background: var(--text-light);
            transition: background 0.3s, box-shadow 0.3s;
        }
        .refresh-btn.active .refresh-dot {
            background: #4caf50;
            box-shadow: 0 0 5px rgba(76,175,80,0.5);
        }
        .search-input {
            width: 100%;
            padding: 0.6rem 1rem 0.6rem 2.4rem;
            border: 1px solid var(--input-border);
            border-radius: 8px;
            font-size: 0.9rem;
            outline: none;
            transition: border-color 0.2s, box-shadow 0.2s;
            background: var(--input-bg);
            color: var(--text);
            box-sizing: border-box;
        }
        .search-input:focus {
            border-color: var(--link);
            box-shadow: 0 0 0 3px var(--input-focus-ring);
        }
        .search-input::placeholder {
            color: var(--search-icon);
        }
        .search-icon {
            position: absolute;
            left: 0.8rem;
            top: 50%;
            transform: translateY(-50%);
            color: var(--search-icon);
            font-size: 0.9rem;
            pointer-events: none;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>qs - 文件共享</h1>
        <nav class="path" aria-label="当前路径">
            {{range $index, $item := .Breadcrumbs}}
                {{if $index}}<span class="path-separator">/</span>{{end}}
                {{if $item.IsCurrent}}<span>{{$item.Name}}</span>{{else}}<a href="{{$item.URL}}">{{$item.Name}}</a>{{end}}
            {{end}}
        </nav>
        {{if .ParentURL}}<a class="parent-link" href="{{.ParentURL}}">← 返回上级目录</a>{{end}}
        <div class="toolbar">
            <div class="search-box">
                <span class="search-icon">🔍</span>
                <input type="text" class="search-input" id="searchInput" placeholder="搜索文件名..." autofocus>
            </div>
            <button class="refresh-btn" id="refreshBtn">
                <span class="refresh-dot"></span>
                自动刷新
            </button>
        </div>
        {{if .Files}}
        <div class="file-list">
            <div class="file-header">
                <span>文件名</span>
                <span>
                    <a href="{{.SizeSortURL}}" class="sort-link{{if eq $.SortField "size"}} active{{end}}">
                        大小{{if eq $.SortField "size"}}{{if eq $.SortOrder "desc"}} ▼{{else}} ▲{{end}}{{end}}
                    </a>
                </span>
                <span>
                    <a href="{{.TimeSortURL}}" class="sort-link{{if eq $.SortField "time"}} active{{end}}">
                        修改时间{{if eq $.SortField "time"}}{{if eq $.SortOrder "desc"}} ▼{{else}} ▲{{end}}{{end}}
                    </a>
                </span>
            </div>
            {{range .Files}}
            <div class="file-item">
                <span class="file-name">
                    {{if .IsDir}}
                    <a class="folder" href="{{.URL}}">
                        <svg class="file-icon" viewBox="0 0 24 24" fill="none" stroke="#fbbc04" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 6a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6z"/></svg>
                        {{.Name}}
                    </a>
                    {{else}}
                    <a href="{{.URL}}">
                        <svg class="file-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6z"/><path d="M14 2v6h6"/></svg>
                        {{.Name}}
                    </a>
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
    <script>
        document.addEventListener('DOMContentLoaded', function() {
            var searchInput = document.getElementById('searchInput');
            var refreshBtn = document.getElementById('refreshBtn');
            var container = document.querySelector('.file-list');
            var refreshTimer = null;

            function getFileItems() {
                return document.querySelectorAll('.file-item');
            }

            function applyFilter(query) {
                var q = query.toLowerCase().trim();
                var items = getFileItems();
                var visibleCount = 0;

                items.forEach(function(item) {
                    var nameEl = item.querySelector('.file-name');
                    if (nameEl.textContent.toLowerCase().includes(q)) {
                        item.style.display = '';
                        visibleCount++;
                    } else {
                        item.style.display = 'none';
                    }
                });

                var noResult = container.querySelector('.no-result');
                if (visibleCount === 0 && q !== '') {
                    if (!noResult) {
                        noResult = document.createElement('div');
                        noResult.className = 'empty no-result';
                        noResult.textContent = '没有匹配的文件';
                        container.appendChild(noResult);
                    }
                    noResult.style.display = '';
                } else if (noResult) {
                    noResult.style.display = 'none';
                }
            }

            // 搜索过滤
            searchInput.addEventListener('input', function() {
                applyFilter(this.value);
            });

            // 自动刷新开关
            refreshBtn.addEventListener('click', function() {
                this.classList.toggle('active');
                if (this.classList.contains('active')) {
                    scheduleRefresh();
                } else if (refreshTimer) {
                    clearTimeout(refreshTimer);
                    refreshTimer = null;
                }
            });

            function scheduleRefresh() {
                refreshTimer = setTimeout(doRefresh, 5000);
            }

            function doRefresh() {
                var searchValue = searchInput.value;

                fetch(window.location.href)
                    .then(function(r) { return r.text(); })
                    .then(function(html) {
                        var parser = new DOMParser();
                        var doc = parser.parseFromString(html, 'text/html');
                        var newList = doc.querySelector('.file-list');
                        var oldList = document.querySelector('.file-list');

                        if (newList && oldList) {
                            oldList.innerHTML = newList.innerHTML;
                        }

                        // 刷新后重新应用搜索过滤
                        if (searchValue) {
                            applyFilter(searchValue);
                        }

                        if (refreshBtn.classList.contains('active')) {
                            scheduleRefresh();
                        }
                    })
                    .catch(function() {
                        if (refreshBtn.classList.contains('active')) {
                            scheduleRefresh();
                        }
                    });
            }
        });
    </script>
</body>
</html>`

var tmpl = template.Must(template.New("index").Parse(indexHTML))

func renderIndex(w http.ResponseWriter, data TemplateData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}
