package inertia

import (
	"encoding/json"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

// Inertia 结构体用于管理 Inertia.js 的核心功能
type Inertia struct {
	sharedData map[string]interface{}
	version    string
	devMode    bool
}

// New 创建一个新的 Inertia 实例
func New() *Inertia {
	return &Inertia{
		sharedData: make(map[string]interface{}),
		version:    "",
		devMode:    false,
	}
}

// Share 添加共享数据
func (i *Inertia) Share(key string, value interface{}) *Inertia {
	i.sharedData[key] = value
	return i
}

// ShareData 批量添加共享数据
func (i *Inertia) ShareData(data map[string]interface{}) *Inertia {
	for key, value := range data {
		i.sharedData[key] = value
	}
	return i
}

// Version 设置版本号
func (i *Inertia) Version(version string) *Inertia {
	i.version = version
	return i
}

// DevMode 设置开发模式
func (i *Inertia) DevMode(enabled bool) *Inertia {
	i.devMode = enabled
	return i
}

// Render 渲染 Inertia 响应
func (i *Inertia) Render(ctx http.Context, component string, props map[string]interface{}) http.Response {
	// 合并共享数据
	finalProps := make(map[string]interface{})
	for key, value := range i.sharedData {
		finalProps[key] = value
	}
	for key, value := range props {
		finalProps[key] = value
	}

	// 检查是否是 Inertia 请求
	if i.isInertiaRequest(ctx) {
		return i.renderInertiaResponse(ctx, component, finalProps)
	}

	// 如果不是 Inertia 请求，返回 HTML 页面
	return i.renderHtmlPage(ctx, component, finalProps)
}

// renderInertiaResponse 渲染 Inertia JSON 响应
func (i *Inertia) renderInertiaResponse(ctx http.Context, component string, props map[string]interface{}) http.Response {
	response := map[string]interface{}{
		"component": component,
		"props":     props,
		"url":       ctx.Request().Url(),
		"version":   i.version,
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		facades.Log().Errorf("Failed to marshal Inertia response: %v", err)
		return ctx.Response().Json(500, map[string]interface{}{
			"error": "Failed to serialize response",
		})
	}

	return ctx.Response().Header("X-Inertia", "true").
		Header("Content-Type", "application/json").
		Data(200, "application/json", jsonData)
}

// renderHtmlPage 渲染 HTML 页面
func (i *Inertia) renderHtmlPage(ctx http.Context, component string, props map[string]interface{}) http.Response {
	// 序列化 props 为 JSON
	propsJson, err := json.Marshal(props)
	if err != nil {
		facades.Log().Errorf("Failed to marshal props: %v", err)
		propsJson = []byte("{}")
	}

	// 创建完整的页面数据
	pageData := map[string]interface{}{
		"component": component,
		"props":     props,
		"url":       ctx.Request().Url(),
		"version":   i.version,
	}

	// 序列化完整的页面数据
	pageJson, err := json.Marshal(pageData)
	if err != nil {
		facades.Log().Errorf("Failed to marshal page data: %v", err)
		pageJson = []byte("{}")
	}

	// 准备模板数据
	templateData := map[string]interface{}{
		"title":      component,
		"component":  component,
		"props_json": string(propsJson),
		"page_json":  string(pageJson),
		"url":        ctx.Request().Url(),
		"version":    i.version,
		"csrf_token": ctx.Request().Header("X-CSRF-TOKEN"), // 从请求头获取 CSRF token
		"dev_mode":   i.devMode,
	}

	// 使用模板渲染 HTML 页面
	return ctx.Response().View().Make("index.tmpl", templateData)
}

// isInertiaRequest 检查是否是 Inertia 请求
func (i *Inertia) isInertiaRequest(ctx http.Context) bool {
	return ctx.Request().Header("X-Inertia") == "true"
}

// IsInertiaRequest 检查是否是 Inertia 请求（导出方法）
func (i *Inertia) IsInertiaRequest(ctx http.Context) bool {
	return i.isInertiaRequest(ctx)
}

// HandleError 处理错误响应
func (i *Inertia) HandleError(ctx http.Context, err error) http.Response {
	if i.isInertiaRequest(ctx) {
		return ctx.Response().Json(500, map[string]interface{}{
			"error": err.Error(),
		})
	}

	// 对于非 Inertia 请求，可以重定向到错误页面
	return ctx.Response().Redirect(302, "/error")
}

// Redirect 处理重定向
func (i *Inertia) Redirect(ctx http.Context, url string) http.Response {
	return ctx.Response().Redirect(302, url)
}
