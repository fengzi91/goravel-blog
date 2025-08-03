package controllers

import (
	"goravel-blog/inertia"
	"strconv"
	"time"

	"github.com/goravel/framework/contracts/http"
)

type BlogController struct {
}

// Index 首页 - 文章列表
func (controller *BlogController) Index(ctx http.Context) http.Response {
	// 获取分页参数
	page, _ := strconv.Atoi(ctx.Request().Input("page", "1"))
	perPage := 10

	// 模拟文章数据（实际项目中会从数据库查询）
	posts := []map[string]interface{}{
		{
			"id":           1,
			"title":        "欢迎来到我的博客",
			"excerpt":      "这是我的第一篇博客文章，介绍了这个博客系统的基本功能...",
			"slug":         "welcome-to-my-blog",
			"published_at": time.Now().AddDate(0, 0, -1),
			"user": map[string]interface{}{
				"id":   1,
				"name": "管理员",
			},
			"tags": []map[string]interface{}{
				{"name": "介绍", "slug": "introduction"},
				{"name": "博客", "slug": "blog"},
			},
		},
		{
			"id":           2,
			"title":        "使用 Goravel 构建现代化应用",
			"excerpt":      "Goravel 是一个优秀的 Go Web 框架，本文将介绍如何使用它构建现代化应用...",
			"slug":         "building-modern-apps-with-goravel",
			"published_at": time.Now().AddDate(0, 0, -2),
			"user": map[string]interface{}{
				"id":   1,
				"name": "管理员",
			},
			"tags": []map[string]interface{}{
				{"name": "Goravel", "slug": "goravel"},
				{"name": "Go", "slug": "go"},
			},
		},
		{
			"id":           3,
			"title":        "Inertia.js 与 SPA 开发",
			"excerpt":      "Inertia.js 让我们可以在不构建 API 的情况下创建 SPA 应用...",
			"slug":         "inertia-js-and-spa-development",
			"published_at": time.Now().AddDate(0, 0, -3),
			"user": map[string]interface{}{
				"id":   1,
				"name": "管理员",
			},
			"tags": []map[string]interface{}{
				{"name": "Inertia.js", "slug": "inertia-js"},
				{"name": "SPA", "slug": "spa"},
			},
		},
	}

	// 计算分页信息
	total := len(posts)
	totalPages := (total + perPage - 1) / perPage

	return inertia.Render(ctx, "Blog/Index", map[string]interface{}{
		"posts":       posts,
		"currentPage": page,
		"perPage":     perPage,
		"total":       total,
		"totalPages":  totalPages,
		"hasNextPage": page < totalPages,
		"hasPrevPage": page > 1,
	})
}

// Show 文章详情页
func (controller *BlogController) Show(ctx http.Context) http.Response {
	slug := ctx.Request().Route("slug")

	// 模拟文章数据
	post := map[string]interface{}{
		"id":           1,
		"title":        "欢迎来到我的博客",
		"content":      "这是我的第一篇博客文章，介绍了这个博客系统的基本功能。\n\n## 功能特性\n\n- 文章列表和详情页\n- 用户登录和注册\n- 文章发布和编辑\n- 标签系统\n- 响应式设计\n\n## 技术栈\n\n- 后端：Goravel (Go)\n- 前端：Inertia.js + React/Vue\n- 数据库：PostgreSQL\n- 样式：Tailwind CSS",
		"excerpt":      "这是我的第一篇博客文章，介绍了这个博客系统的基本功能...",
		"slug":         slug,
		"published_at": time.Now().AddDate(0, 0, -1),
		"user": map[string]interface{}{
			"id":   1,
			"name": "管理员",
		},
		"tags": []map[string]interface{}{
			{"name": "介绍", "slug": "introduction"},
			{"name": "博客", "slug": "blog"},
		},
	}

	// 模拟相关文章
	relatedPosts := []map[string]interface{}{
		{
			"id":           2,
			"title":        "使用 Goravel 构建现代化应用",
			"excerpt":      "Goravel 是一个优秀的 Go Web 框架...",
			"slug":         "building-modern-apps-with-goravel",
			"published_at": time.Now().AddDate(0, 0, -2),
			"user": map[string]interface{}{
				"id":   1,
				"name": "管理员",
			},
		},
		{
			"id":           3,
			"title":        "Inertia.js 与 SPA 开发",
			"excerpt":      "Inertia.js 让我们可以在不构建 API 的情况下创建 SPA 应用...",
			"slug":         "inertia-js-and-spa-development",
			"published_at": time.Now().AddDate(0, 0, -3),
			"user": map[string]interface{}{
				"id":   1,
				"name": "管理员",
			},
		},
	}

	return inertia.Render(ctx, "Blog/Show", map[string]interface{}{
		"post":         post,
		"relatedPosts": relatedPosts,
	})
}

// Create 创建文章页面
func (controller *BlogController) Create(ctx http.Context) http.Response {
	// 模拟标签数据
	tags := []map[string]interface{}{
		{"id": 1, "name": "技术", "slug": "tech"},
		{"id": 2, "name": "编程", "slug": "programming"},
		{"id": 3, "name": "Go", "slug": "go"},
		{"id": 4, "name": "Goravel", "slug": "goravel"},
		{"id": 5, "name": "Inertia.js", "slug": "inertia-js"},
	}

	return inertia.Render(ctx, "Blog/Create", map[string]interface{}{
		"tags": tags,
	})
}

// Store 保存文章
func (controller *BlogController) Store(ctx http.Context) http.Response {
	// 获取表单数据
	title := ctx.Request().Input("title")
	content := ctx.Request().Input("content")

	// 简单的验证
	if title == "" || content == "" {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "标题和内容不能为空",
		})
	}

	// 模拟保存成功，重定向到首页
	return inertia.Redirect(ctx, "/blog")
}

// Edit 编辑文章页面
func (controller *BlogController) Edit(ctx http.Context) http.Response {
	slug := ctx.Request().Route("slug")

	// 模拟文章数据
	post := map[string]interface{}{
		"id":      1,
		"title":   "欢迎来到我的博客",
		"content": "这是我的第一篇博客文章...",
		"excerpt": "这是我的第一篇博客文章，介绍了这个博客系统的基本功能...",
		"slug":    slug,
		"status":  "published",
		"tags": []map[string]interface{}{
			{"id": 1, "name": "介绍", "slug": "introduction"},
			{"id": 2, "name": "博客", "slug": "blog"},
		},
	}

	// 模拟标签数据
	tags := []map[string]interface{}{
		{"id": 1, "name": "技术", "slug": "tech"},
		{"id": 2, "name": "编程", "slug": "programming"},
		{"id": 3, "name": "Go", "slug": "go"},
		{"id": 4, "name": "Goravel", "slug": "goravel"},
		{"id": 5, "name": "Inertia.js", "slug": "inertia-js"},
	}

	return inertia.Render(ctx, "Blog/Edit", map[string]interface{}{
		"post": post,
		"tags": tags,
	})
}

// Update 更新文章
func (controller *BlogController) Update(ctx http.Context) http.Response {
	slug := ctx.Request().Route("slug")

	// 获取表单数据
	title := ctx.Request().Input("title")
	content := ctx.Request().Input("content")

	// 简单的验证
	if title == "" || content == "" {
		return ctx.Response().Json(400, map[string]interface{}{
			"error": "标题和内容不能为空",
		})
	}

	// 模拟更新成功，重定向到文章详情页
	return inertia.Redirect(ctx, "/blog/"+slug)
}
