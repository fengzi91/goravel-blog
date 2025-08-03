# Goravel Inertia.js 适配器

这是一个为 Goravel 框架开发的 Inertia.js 适配器，让你可以在 Go 后端和前端 SPA 框架（如 React、Vue、Svelte 等）之间实现无缝集成。

## 功能特性

- ✅ 自动检测 Inertia 请求
- ✅ 支持 JSON 响应和 HTML 页面渲染
- ✅ 共享数据管理
- ✅ 版本控制
- ✅ 错误处理
- ✅ 简化的 API

## 安装和配置

### 1. 注册服务提供者

在 `bootstrap/app.go` 中注册 Inertia 服务提供者：

```go
import (
    "goravel-blog/app/providers"
    // ... 其他导入
)

func (app *Application) Providers() []foundation.ServiceProvider {
    return []foundation.ServiceProvider{
        // ... 其他服务提供者
        &providers.InertiaServiceProvider{},
    }
}
```

### 2. 配置中间件（可选）

在 `app/http/kernel.go` 中添加 Inertia 中间件：

```go
func (kernel Kernel) Middleware() []http.Middleware {
    return []http.Middleware{
        &middleware.InertiaMiddleware{},
    }
}
```

## 使用方法

### 基本用法

```go
package controllers

import (
    "goravel-blog/inertia"
    "github.com/goravel/framework/contracts/http"
)

type HomeController struct{}

func (controller *HomeController) Index(ctx http.Context) http.Response {
    return inertia.Render(ctx, "Home", map[string]interface{}{
        "title": "欢迎来到我的博客",
        "posts": []map[string]interface{}{
            {
                "id":    1,
                "title": "第一篇博客文章",
                "content": "这是内容...",
            },
        },
    })
}
```

### 共享数据

```go
// 在服务提供者中设置全局共享数据
func (receiver *InertiaServiceProvider) Boot(app foundation.Application) {
    inertia.ShareData(map[string]interface{}{
        "app_name": "我的应用",
        "user":     nil, // 用户信息
    })
}

// 在控制器中添加页面特定数据
func (controller *HomeController) Index(ctx http.Context) http.Response {
    return inertia.Render(ctx, "Home", map[string]interface{}{
        "title": "首页",
        "posts": getPosts(),
    })
}
```

### 版本控制

```go
// 设置版本号
inertia.Version("1.0.0")

// 设置开发模式
inertia.DevMode(true)

// 或者动态设置版本号
inertia.Version(fmt.Sprintf("%d", time.Now().Unix()))
```

### 错误处理

```go
func (controller *PostController) Show(ctx http.Context) http.Response {
    post, err := getPost(ctx.Request().Route("id"))
    if err != nil {
        return inertia.HandleError(ctx, err)
    }

    return inertia.Render(ctx, "Post", map[string]interface{}{
        "post": post,
    })
}
```

## 前端集成

### 1. 安装 Inertia.js

```bash
npm install @inertiajs/react @inertiajs/inertia-react
# 或者 Vue
npm install @inertiajs/vue3 @inertiajs/inertia-vue3
```

### 2. 设置前端应用

```javascript
// React 示例
import { createInertiaApp } from '@inertiajs/react'
import { createRoot } from 'react-dom/client'

createInertiaApp({
  resolve: (name) => {
    const pages = import.meta.glob('./Pages/**/*.jsx', { eager: true })
    return pages[`./Pages/${name}.jsx`]
  },
  setup({ el, App, props }) {
    createRoot(el).render(<App {...props} />)
  },
})
```

### 3. 创建页面组件

```jsx
// Pages/Home.jsx
import { Head } from '@inertiajs/react'

export default function Home({ title, posts }) {
  return (
    <>
      <Head title={title} />
      <div>
        <h1>{title}</h1>
        {posts.map((post) => (
          <div key={post.id}>
            <h2>{post.title}</h2>
            <p>{post.content}</p>
          </div>
        ))}
      </div>
    </>
  )
}
```

## API 参考

### Inertia 结构体

```go
type Inertia struct {
    sharedData map[string]interface{}
    version    string
}
```

### 主要方法

#### `New() *Inertia`

创建新的 Inertia 实例。

#### `Render(ctx http.Context, component string, props map[string]interface{}) http.Response`

渲染 Inertia 页面。

#### `Share(key string, value interface{}) *Inertia`

添加共享数据。

#### `ShareData(data map[string]interface{}) *Inertia`

批量添加共享数据。

#### `Version(version string) *Inertia`

设置版本号。

#### `DevMode(enabled bool) *Inertia`

设置开发模式。

#### `IsInertiaRequest(ctx http.Context) bool`

检查是否是 Inertia 请求。

#### `HandleError(ctx http.Context, err error) http.Response`

处理错误响应。

### 辅助函数

#### `inertia.Render(ctx, component, props)`

快速渲染页面。

#### `inertia.Share(key, value)`

快速添加共享数据。

#### `inertia.ShareData(data)`

快速批量添加共享数据。

#### `inertia.Version(version)`

快速设置版本号。

#### `inertia.DevMode(enabled)`

快速设置开发模式。

## 响应格式

### Inertia JSON 响应

```json
{
  "component": "Home",
  "props": {
    "title": "首页",
    "posts": [...]
  },
  "url": "/",
  "version": "1.0.0"
}
```

这是标准的 Inertia.js 响应格式，包含：

- `component`: 组件名称
- `props`: 传递给组件的属性
- `url`: 当前页面 URL
- `version`: 版本号（用于缓存控制）

### HTML 页面响应

HTML 页面从 `resources/views/index.tmpl` 模板文件渲染，支持以下变量：

- `{{ .title }}` - 页面标题
- `{{ .component }}` - 组件名称
- `{{ .props_json }}` - 序列化的属性 JSON
- `{{ .page_json }}` - 完整的 Inertia 页面数据 JSON
- `{{ .url }}` - 当前 URL
- `{{ .version }}` - 版本号
- `{{ .csrf_token }}` - CSRF 令牌
- `{{ .dev_mode }}` - 开发模式标志

```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>{{ .title }}</title>

    <!-- Inertia Data -->
    <script>
      window.Inertia = {
          component: '{{ .component }}',
          props: {{ .props_json }},
          url: '{{ .url }}',
          version: '{{ .version }}'
      };
    </script>
  </head>
  <body>
    <div id="app" data-page="{{ .page_json }}"></div>
  </body>
</html>
```

## 最佳实践

1. **使用服务提供者**：在服务提供者中设置全局共享数据
2. **版本控制**：使用版本号来管理缓存
3. **错误处理**：使用 `HandleError` 方法处理错误
4. **类型安全**：为你的 props 定义接口或结构体
5. **性能优化**：合理使用共享数据，避免重复传输

## 示例项目

查看项目中的示例文件：

- `app/http/controllers/inertia_controller.go` - 控制器示例
- `resources/js/app.js` - 前端集成示例
- `routes/web.go` - 路由配置示例

## 贡献

欢迎提交 Issue 和 Pull Request 来改进这个适配器。

## 许可证

MIT License
