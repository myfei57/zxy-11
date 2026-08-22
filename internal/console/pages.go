package console

import (
	"html/template"
	"net/http"
)

var templates = template.Must(template.New("pages").Parse(`
{{define "layout"}}<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>{{.Title}}</title>
<style>
body{font-family:sans-serif;margin:24px;color:#222}
nav a{margin-right:12px}
table{border-collapse:collapse;margin-top:12px}
td,th{border:1px solid #ccc;padding:6px 10px;font-size:13px}
</style></head><body>
<nav><a href="/">总览</a><a href="/console/buckets">桶</a><a href="/console/uploads">上传</a><a href="/console/lifecycle">生命周期</a><a href="/console/audit">审计</a></nav>
<h2>{{.Title}}</h2>{{.Body}}</body></html>{{end}}
{{define "index"}}{{template "layout" .}}{{end}}
{{define "buckets"}}{{template "layout" .}}{{end}}
{{define "uploads"}}{{template "layout" .}}{{end}}
{{define "lifecycle"}}{{template "layout" .}}{{end}}
{{define "audit"}}{{template "layout" .}}{{end}}
`))

type pageData struct {
	Title string
	Body  template.HTML
}

func (a *API) render(w http.ResponseWriter, name, title string, body template.HTML) {
	data := pageData{Title: title, Body: body}
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *API) IndexPage(w http.ResponseWriter, r *http.Request) {
	s := a.state.Summarize()
	body := template.HTML(`<p>租户 ` + itoa(s.Tenants) + ` 个，桶 ` + itoa(s.Buckets) + ` 个，对象 ` + itoa(s.Objects) + ` 个（活跃 ` + itoa(s.Active) + `，已归档 ` + itoa(s.Archived) + `），在途上传 ` + itoa(s.Uploads) + ` 个。</p>`)
	a.render(w, "index", "总览", body)
}

func (a *API) BucketsPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, b := range a.state.Buckets() {
		rows += `<tr><td>` + b.Name + `</td><td>` + b.TenantID + `</td><td>` + b.Status + `</td><td>gen ` + itoa(b.Generation) + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>桶</th><th>租户</th><th>状态</th><th>代际</th></tr>` + rows + `</table>`)
	a.render(w, "buckets", "桶管理", body)
}

func (a *API) UploadsPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, u := range a.state.ActiveUploads() {
		rows += `<tr><td>` + u.Key + `</td><td>` + u.Status + `</td><td>` + itoa64(u.Reserved) + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>对象</th><th>状态</th><th>预留</th></tr>` + rows + `</table>`)
	a.render(w, "uploads", "上传会话", body)
}

func (a *API) LifecyclePage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, rule := range a.state.AllRules() {
		rows += `<tr><td>` + rule.BucketID + `</td><td>` + rule.Prefix + `</td><td>` + itoa(rule.ArchiveDays) + `</td><td>` + itoa(rule.ExpireDays) + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>桶</th><th>前缀</th><th>归档天数</th><th>过期天数</th></tr>` + rows + `</table>`)
	a.render(w, "lifecycle", "生命周期策略", body)
}

func (a *API) AuditPage(w http.ResponseWriter, r *http.Request) {
	rows := ""
	for _, e := range a.state.RecentAudit(50) {
		rows += `<tr><td>` + e.Action + `</td><td>` + e.Target + `</td><td>` + e.Detail + `</td><td>` + e.At.Format("2006-01-02 15:04:05") + `</td></tr>`
	}
	body := template.HTML(`<table><tr><th>动作</th><th>对象</th><th>详情</th><th>时间</th></tr>` + rows + `</table>`)
	a.render(w, "audit", "审计日志", body)
}
