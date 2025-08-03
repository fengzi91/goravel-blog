package controllers

import (
	"goravel-blog/inertia"

	"github.com/goravel/framework/contracts/http"
)

type AuthController struct {
}

// Login 登录页面
func (controller *AuthController) Login(ctx http.Context) http.Response {
	return inertia.Render(ctx, "Auth/Login", map[string]interface{}{
		"title": "登录",
	})
}

// Authenticate 处理登录
func (controller *AuthController) Authenticate(ctx http.Context) http.Response {
	email := ctx.Request().Input("email")
	password := ctx.Request().Input("password")

	// 简单的验证
	if email == "" || password == "" {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "邮箱和密码不能为空",
		})
	}

	// 模拟登录成功（实际项目中会验证用户凭据）
	// 这里简单检查是否是管理员邮箱
	if email == "admin@example.com" && password == "password" {
		// 模拟登录成功
		return inertia.Redirect(ctx, "/blog")
	}

	return ctx.Response().Json(401, map[string]interface{}{
		"error": "邮箱或密码错误",
	})
}

// Register 注册页面
func (controller *AuthController) Register(ctx http.Context) http.Response {
	return inertia.Render(ctx, "Auth/Register", map[string]interface{}{
		"title": "注册",
	})
}

// Store 处理注册
func (controller *AuthController) Store(ctx http.Context) http.Response {
	name := ctx.Request().Input("name")
	email := ctx.Request().Input("email")
	password := ctx.Request().Input("password")
	passwordConfirm := ctx.Request().Input("password_confirm")

	// 简单的验证
	if name == "" || email == "" || password == "" {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "所有字段都是必填的",
		})
	}

	if password != passwordConfirm {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "密码确认不匹配",
		})
	}

	if len(password) < 6 {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "密码至少需要6个字符",
		})
	}

	// 模拟注册成功（实际项目中会保存到数据库）
	return inertia.Redirect(ctx, "/blog")
}

// Logout 退出登录
func (controller *AuthController) Logout(ctx http.Context) http.Response {
	// 模拟退出登录
	return inertia.Redirect(ctx, "/blog")
}
