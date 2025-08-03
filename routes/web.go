package routes

import (
	"goravel-blog/app/http/controllers"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/support"
)

func Web() {
	// 保留原有的欢迎页面路由
	facades.Route().Get("/welcome", func(ctx http.Context) http.Response {
		return ctx.Response().View().Make("welcome.tmpl", map[string]any{
			"version": support.Version,
		})
	})

	// 博客控制器
	blogController := &controllers.BlogController{}

	// 博客路由
	facades.Route().Get("/", blogController.Index)                // 首页 - 文章列表
	facades.Route().Get("/blog", blogController.Index)            // 文章列表
	facades.Route().Get("/blog/create", blogController.Create)    // 创建文章页面
	facades.Route().Post("/blog", blogController.Store)           // 保存文章
	facades.Route().Get("/blog/{slug}", blogController.Show)      // 文章详情页
	facades.Route().Get("/blog/{slug}/edit", blogController.Edit) // 编辑文章页面
	facades.Route().Put("/blog/{slug}", blogController.Update)    // 更新文章

	// 认证控制器
	authController := &controllers.AuthController{}

	// 认证路由
	facades.Route().Get("/login", authController.Login)         // 登录页面
	facades.Route().Post("/login", authController.Authenticate) // 处理登录
	facades.Route().Get("/register", authController.Register)   // 注册页面
	facades.Route().Post("/register", authController.Store)     // 处理注册
	facades.Route().Post("/logout", authController.Logout)      // 退出登录
}
