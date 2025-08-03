package middleware

import (
	"goravel-blog/inertia"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type InertiaMiddleware struct {
}

func (middleware *InertiaMiddleware) Handle(ctx http.Context) http.Response {
	// 获取 Inertia 实例
	inertiaInstance, err := facades.App().Make("inertia")
	if err != nil {
		// 如果无法获取 Inertia 实例，继续处理请求
		return nil
	}

	instance := inertiaInstance.(*inertia.Inertia)

	// 检查是否是 Inertia 请求
	if instance.IsInertiaRequest(ctx) {
		// 设置 Inertia 相关的响应头
		ctx.Response().Header("X-Inertia", "true")
	}

	// 继续处理请求
	return nil
}

// IsInertiaRequest 检查是否是 Inertia 请求（导出方法供外部使用）
func (middleware *InertiaMiddleware) IsInertiaRequest(ctx http.Context) bool {
	return ctx.Request().Header("X-Inertia") == "true"
}
