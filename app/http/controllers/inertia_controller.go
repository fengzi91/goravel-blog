package controllers

import (
	"goravel-blog/inertia"

	"github.com/goravel/framework/contracts/http"
)

type InertiaController struct {
}

// Index 首页
func (controller *InertiaController) Index(ctx http.Context) http.Response {
	// 渲染页面
	return inertia.Render(ctx, "Home/Index", map[string]interface{}{
		"title":       "欢迎来到 Goravel Blog",
		"description": "这是一个使用 Goravel 和 Inertia.js 构建的博客系统",
		"posts": []map[string]interface{}{
			{
				"id":      1,
				"title":   "第一篇博客文章",
				"excerpt": "这是第一篇博客文章的摘要...",
			},
			{
				"id":      2,
				"title":   "第二篇博客文章",
				"excerpt": "这是第二篇博客文章的摘要...",
			},
		},
	})
}

// About 关于页面
func (controller *InertiaController) About(ctx http.Context) http.Response {
	return inertia.Render(ctx, "About", map[string]interface{}{
		"title":   "关于我们",
		"content": "这是一个使用 Goravel 框架和 Inertia.js 构建的现代化博客系统。",
	})
}

// Contact 联系页面
func (controller *InertiaController) Contact(ctx http.Context) http.Response {
	return inertia.Render(ctx, "Contact", map[string]interface{}{
		"title": "联系我们",
		"form": map[string]interface{}{
			"name":    "",
			"email":   "",
			"message": "",
		},
	})
}
