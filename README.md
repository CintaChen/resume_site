# CINTA 简历网站

前端使用 Vue 3 和 Vite，Go 后端只使用标准库。原版 `main.html` 保留供对照，新页面的入口是 `frontend/index.html`。

## 本地运行

先在项目根目录构建前端并启动 Go。Windows PowerShell 可以用 `npm.cmd` 调用 npm。

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run build
go run main.go
```

打开 [http://localhost:8000](http://localhost:8000)。前端开发时保留 Go 进程，在另一个终端执行 `npm.cmd --prefix frontend run dev`，打开 Vite 输出的网址。Vite 会把 `/api` 请求转发到 Go。

## 验证接口

```powershell
curl.exe -i http://localhost:8000/api/stats
curl.exe -i http://localhost:8000/api/stats
'{"name":"Cinta","content":"Hello from curl"}' | curl.exe -i -H 'Content-Type: application/json' --data-binary '@-' http://localhost:8000/api/messages
curl.exe -i http://localhost:8000/api/messages
curl.exe -i http://localhost:8000/api/projects
```

两次统计请求的计数相差 1。发布成功返回 `201` 和 `{"ok":true}`，随后查询时可看到新留言。留言按时间倒序，最多返回 50 条。项目接口返回 3 个示例项目，其中两个外链是占位地址。

## 容器部署

- Go 监听容器的 `8000` 端口，收到停止信号时会等待进行中的请求完成。
- 一起部署时，把构建好的前端复制到容器工作目录的 `frontend/dist`。如果前端单独托管，由前端域名反向代理 `/api/*` 到 Go 容器。
- 默认在工作目录写入 `data.json`。容器里可设置 `RESUME_DATA_FILE=/data/data.json`，把可写的持久卷挂到整个 `/data` 目录。应用在同一目录写临时文件，再替换数据文件。
- 一个数据文件由一个 Go 实例管理。重启或替换容器时复用同一持久卷。
