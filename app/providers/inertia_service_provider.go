package providers

import (
	"goravel-blog/inertia"

	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/facades"
)

type InertiaServiceProvider struct {
}

func (receiver *InertiaServiceProvider) Register(app foundation.Application) {
	// 注册 Inertia 实例到容器
	facades.App().Singleton("inertia", func(app foundation.Application) (any, error) {
		return inertia.New(), nil
	})
}

func (receiver *InertiaServiceProvider) Boot(app foundation.Application) {
	// 设置默认的共享数据
	inertiaInstance, err := facades.App().Make("inertia")
	if err != nil {
		return
	}
	instance := inertiaInstance.(*inertia.Inertia)

	// 设置版本号（可以从配置文件或环境变量获取）
	instance.Version("1.0.0")

	// 设置开发模式（可以从环境变量获取）
	instance.DevMode(facades.Config().GetBool("app.debug", false))

	// 设置全局共享数据
	instance.ShareData(map[string]interface{}{
		"app_name": "Goravel Blog",
		"user":     nil, // 用户信息将在中间件中设置
	})
}
