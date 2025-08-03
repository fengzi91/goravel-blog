import { createSignal } from 'solid-js'

export default function BlogShow(props) {
  const [post, setPost] = createSignal(props.post || {})
  const [relatedPosts, setRelatedPosts] = createSignal(props.relatedPosts || [])

  // 格式化日期
  const formatDate = (dateString) => {
    const date = new Date(dateString)
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    })
  }

  // 渲染 Markdown 内容（简单实现）
  const renderContent = (content) => {
    if (!content) return ''

    return content
      .split('\n')
      .map((line, index) => {
        if (line.startsWith('## ')) {
          return `<h2 class="text-2xl font-bold text-gray-900 mt-8 mb-4">${line.substring(3)}</h2>`
        }
        if (line.startsWith('### ')) {
          return `<h3 class="text-xl font-bold text-gray-900 mt-6 mb-3">${line.substring(4)}</h3>`
        }
        if (line.startsWith('- ')) {
          return `<li class="ml-4">${line.substring(2)}</li>`
        }
        if (line.trim() === '') {
          return '<br>'
        }
        return `<p class="mb-4 leading-relaxed">${line}</p>`
      })
      .join('')
  }

  return (
    <>
      <div class="min-h-screen bg-gray-50">
        {/* 头部 */}
        <header class="bg-white shadow-sm">
          <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div class="flex justify-between items-center py-6">
              <div class="flex items-center">
                <a href="/" class="text-3xl font-bold text-gray-900 hover:text-teal-600">
                  我的博客
                </a>
              </div>
              <div class="flex items-center space-x-4">
                <a href="/login" class="text-gray-600 hover:text-gray-900">
                  登录
                </a>
                <a href="/register" class="text-gray-600 hover:text-gray-900">
                  注册
                </a>
                <a href="/blog/create" class="bg-teal-600 text-white px-4 py-2 rounded-md hover:bg-teal-700">
                  写文章
                </a>
              </div>
            </div>
          </div>
        </header>

        {/* 主要内容 */}
        <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
            {/* 文章内容 */}
            <div class="lg:col-span-2">
              <article class="bg-white rounded-lg shadow-md overflow-hidden">
                <div class="p-8">
                  {/* 文章头部信息 */}
                  <div class="mb-8">
                    <div class="flex items-center space-x-2 mb-4">
                      <span class="text-sm text-gray-500">{formatDate(post().published_at)}</span>
                      <span class="text-gray-300">•</span>
                      <span class="text-sm text-gray-600">{post().user?.name || '匿名用户'}</span>
                    </div>

                    <h1 class="text-4xl font-bold text-gray-900 mb-4">{post().title}</h1>

                    <p class="text-xl text-gray-600 mb-6">{post().excerpt}</p>

                    {/* 标签 */}
                    {post().tags && post().tags.length > 0 && (
                      <div class="flex flex-wrap gap-2">
                        {post().tags.map((tag) => (
                          <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-teal-100 text-teal-800">{tag.name}</span>
                        ))}
                      </div>
                    )}
                  </div>

                  {/* 文章内容 */}
                  <div class="prose prose-lg max-w-none" innerHTML={renderContent(post().content)} />

                  {/* 文章底部 */}
                  <div class="mt-12 pt-8 border-t border-gray-200">
                    <div class="flex items-center justify-between">
                      <div class="flex items-center space-x-4">
                        <span class="text-sm text-gray-500">发布于 {formatDate(post().published_at)}</span>
                      </div>

                      <div class="flex items-center space-x-4">
                        <a href={`/blog/${post().slug}/edit`} class="text-teal-600 hover:text-teal-800 font-medium">
                          编辑文章
                        </a>
                        <a href="/" class="text-gray-600 hover:text-gray-800 font-medium">
                          返回首页
                        </a>
                      </div>
                    </div>
                  </div>
                </div>
              </article>
            </div>

            {/* 侧边栏 */}
            <div class="lg:col-span-1">
              {/* 相关文章 */}
              {relatedPosts().length > 0 && (
                <div class="bg-white rounded-lg shadow-md p-6 mb-6">
                  <h3 class="text-lg font-bold text-gray-900 mb-4">相关文章</h3>
                  <div class="space-y-4">
                    {relatedPosts().map((relatedPost) => (
                      <div class="border-b border-gray-200 pb-4 last:border-b-0">
                        <h4 class="font-medium text-gray-900 mb-2">
                          <a href={`/blog/${relatedPost.slug}`} class="hover:text-teal-600 transition-colors duration-200">
                            {relatedPost.title}
                          </a>
                        </h4>
                        <p class="text-sm text-gray-600 mb-2">{relatedPost.excerpt}</p>
                        <div class="flex items-center justify-between text-xs text-gray-500">
                          <span>{relatedPost.user?.name}</span>
                          <span>{formatDate(relatedPost.published_at)}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* 作者信息 */}
              <div class="bg-white rounded-lg shadow-md p-6">
                <h3 class="text-lg font-bold text-gray-900 mb-4">关于作者</h3>
                <div class="flex items-center space-x-3">
                  <div class="w-12 h-12 bg-teal-100 rounded-full flex items-center justify-center">
                    <span class="text-teal-600 font-bold text-lg">{post().user?.name?.charAt(0) || 'A'}</span>
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-900">{post().user?.name || '匿名用户'}</h4>
                    <p class="text-sm text-gray-600">博客作者</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </main>

        {/* 页脚 */}
        <footer class="bg-white border-t border-gray-200 mt-16">
          <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
            <div class="text-center text-gray-500">
              <p>&copy; 2024 我的博客. 使用 Goravel + Inertia.js + SolidJS 构建.</p>
            </div>
          </div>
        </footer>
      </div>
    </>
  )
}
