package inertia

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

// GetInertia 全局函数，用于快速获取 Inertia 实例
func GetInertia() *Inertia {
	inertiaInstance, err := facades.App().Make("inertia")
	if err != nil {
		// 如果无法获取实例，返回一个新的实例
		return New()
	}
	return inertiaInstance.(*Inertia)
}

// Render 快速渲染 Inertia 页面
func Render(ctx http.Context, component string, props map[string]interface{}) http.Response {
	return GetInertia().Render(ctx, component, props)
}

// Share 快速添加共享数据
func Share(key string, value interface{}) {
	GetInertia().Share(key, value)
}

// ShareData 快速批量添加共享数据
func ShareData(data map[string]interface{}) {
	GetInertia().ShareData(data)
}

// Version 快速设置版本号
func Version(version string) {
	GetInertia().Version(version)
}

// DevMode 快速设置开发模式
func DevMode(enabled bool) {
	GetInertia().DevMode(enabled)
}

// HandleError 快速处理错误
func HandleError(ctx http.Context, err error) http.Response {
	return GetInertia().HandleError(ctx, err)
}

// Redirect 快速重定向
func Redirect(ctx http.Context, url string) http.Response {
	return GetInertia().Redirect(ctx, url)
}
