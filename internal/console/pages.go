package console

import (
	"net/http"
	"strings"
)

type page struct {
	Title   string
	Heading string
	Body    string
}

var pages = map[string]page{
	"cameras": {
		Title:   "摄像头控制台",
		Heading: "摄像头与录像通道",
		Body:    pageCameras,
	},
	"playback": {
		Title:   "回放控制台",
		Heading: "录像回放",
		Body:    pagePlayback,
	},
	"alarms": {
		Title:   "告警控制台",
		Heading: "运动检测告警",
		Body:    pageAlarms,
	},
	"audit": {
		Title:   "审计控制台",
		Heading: "全链路事件审计",
		Body:    pageAudit,
	},
}

func renderPage(name string) string {
	p, ok := pages[name]
	if !ok {
		p = page{Title: "VideoSentry", Heading: "视频监控平台"}
	}
	return pageLayout(p.Title, p.Heading, p.Body)
}

func pageLayout(title, heading, body string) string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + ` · VideoSentry</title>
<link rel="stylesheet" href="/assets/style.css">
</head>
<body>
<header class="topbar">
  <span class="brand">VideoSentry 视频监控录像与告警留存平台</span>
  <nav>
    <a href="/cameras">摄像头</a>
    <a href="/playback">回放</a>
    <a href="/alarms">告警</a>
    <a href="/audit">审计</a>
  </nav>
</header>
<main>
  <h1>` + heading + `</h1>
  ` + body + `
</main>
<script src="/assets/app.js"></script>
</body>
</html>`
}

func (s *Server) handleCamerasPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "cameras")
}

func (s *Server) handlePlaybackPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "playback")
}

func (s *Server) handleAlarmsPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "alarms")
}

func (s *Server) handleAuditPage(w http.ResponseWriter, _ *http.Request) {
	servePage(w, "audit")
}

func servePage(w http.ResponseWriter, name string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = strings.NewReader(renderPage(name)).WriteTo(w)
}
