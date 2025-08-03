package main

import (
	"fmt"
	"goravel-blog/inertia"

	"github.com/goravel/framework/contracts/http"
)

// 这是一个使用示例，展示如何在控制器中使用 Inertia

// HomeController 首页控制器示例
type HomeController struct{}

// Index 首页
func (controller *HomeController) Index(ctx http.Context) http.Response {
	// 使用简化的 API 渲染页面
	return inertia.Render(ctx, "Home", map[string]interface{}{
		"title":       "欢迎来到我的博客",
		"description": "这是一个使用 Goravel 和 Inertia.js 构建的博客系统",
		"posts": []map[string]interface{}{
			{
				"id":      1,
				"title":   "第一篇博客文章",
				"excerpt": "这是第一篇博客文章的摘要...",
				"author":  "张三",
				"date":    "2024-01-01",
			},
			{
				"id":      2,
				"title":   "第二篇博客文章",
				"excerpt": "这是第二篇博客文章的摘要...",
				"author":  "李四",
				"date":    "2024-01-02",
			},
		},
		"stats": map[string]interface{}{
			"total_posts": 100,
			"total_users": 50,
			"total_views": 1000,
		},
	})
}

// PostController 文章控制器示例
type PostController struct{}

// Show 显示文章详情
func (controller *PostController) Show(ctx http.Context) http.Response {
	postID := ctx.Request().Route("id")

	// 模拟从数据库获取文章
	post := map[string]interface{}{
		"id":      postID,
		"title":   fmt.Sprintf("文章 %s", postID),
		"content": "这是文章的详细内容...",
		"author":  "张三",
		"date":    "2024-01-01",
		"tags":    []string{"技术", "编程", "Go"},
	}

	return inertia.Render(ctx, "Post", map[string]interface{}{
		"post": post,
		"related_posts": []map[string]interface{}{
			{
				"id":    "1",
				"title": "相关文章1",
			},
			{
				"id":    "2",
				"title": "相关文章2",
			},
		},
	})
}

// UserController 用户控制器示例
type UserController struct{}

// Profile 用户资料页面
func (controller *UserController) Profile(ctx http.Context) http.Response {
	// 模拟用户数据
	user := map[string]interface{}{
		"id":       1,
		"name":     "张三",
		"email":    "zhangsan@example.com",
		"avatar":   "/avatars/zhangsan.jpg",
		"bio":      "热爱编程的程序员",
		"location": "北京",
	}

	// 模拟用户的文章
	posts := []map[string]interface{}{
		{
			"id":    1,
			"title": "我的第一篇文章",
			"date":  "2024-01-01",
		},
		{
			"id":    2,
			"title": "我的第二篇文章",
			"date":  "2024-01-02",
		},
	}

	return inertia.Render(ctx, "User/Profile", map[string]interface{}{
		"user":  user,
		"posts": posts,
	})
}

// AdminController 管理员控制器示例
type AdminController struct{}

// Dashboard 管理面板
func (controller *AdminController) Dashboard(ctx http.Context) http.Response {
	// 模拟统计数据
	stats := map[string]interface{}{
		"total_users":    1000,
		"total_posts":    500,
		"total_comments": 2000,
		"total_views":    50000,
	}

	// 模拟最近活动
	recent_activities := []map[string]interface{}{
		{
			"type": "user_registered",
			"user": "新用户",
			"time": "2024-01-01 10:00:00",
		},
		{
			"type": "post_published",
			"user": "张三",
			"post": "新文章标题",
			"time": "2024-01-01 09:30:00",
		},
	}

	return inertia.Render(ctx, "Admin/Dashboard", map[string]interface{}{
		"stats":             stats,
		"recent_activities": recent_activities,
	})
}

// 演示如何使用共享数据
func demonstrateSharedData() {
	// 设置全局共享数据
	inertia.ShareData(map[string]interface{}{
		"app_name": "我的博客",
		"version":  "1.0.0",
		"user":     nil, // 用户信息将在中间件中设置
	})

	// 添加单个共享数据
	inertia.Share("site_description", "一个现代化的博客平台")
	inertia.Share("contact_email", "contact@example.com")

	// 设置版本号
	inertia.Version("1.0.0")
}

// 演示错误处理
func demonstrateErrorHandling(ctx http.Context, err error) http.Response {
	// 使用 Inertia 的错误处理方法
	return inertia.HandleError(ctx, err)
}

func main() {
	// 这个文件主要用于演示，实际使用时不需要 main 函数
	fmt.Println("Inertia 使用示例")

	// 演示共享数据设置
	demonstrateSharedData()
}
