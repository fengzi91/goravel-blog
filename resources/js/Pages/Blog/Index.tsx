import { createSignal, createEffect } from 'solid-js'

export default function BlogIndex(props) {
  const [posts, setPosts] = createSignal(props.posts || [])
  const [currentPage, setCurrentPage] = createSignal(props.currentPage || 1)
  const [totalPages, setTotalPages] = createSignal(props.totalPages || 1)
  const [hasNextPage, setHasNextPage] = createSignal(props.hasNextPage || false)
  const [hasPrevPage, setHasPrevPage] = createSignal(props.hasPrevPage || false)

  // 格式化日期
  const formatDate = (dateString) => {
    const date = new Date(dateString)
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    })
  }

  // 分页导航
  const goToPage = (page) => {
    window.location.href = `/?page=${page}`
  }

  return (
    <>
      <div class="min-h-screen bg-gray-50">
        {/* 头部 */}
        <header class="bg-white shadow-sm">
          <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div class="flex justify-between items-center py-6">
              <div class="flex items-center">
                <h1 class="text-3xl font-bold text-gray-900">我的博客</h1>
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
        <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          {/* 文章列表 */}
          <div class="space-y-8">
            {posts().map((post) => (
              <article class="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition-shadow duration-300">
                <div class="p-6">
                  <div class="flex items-center space-x-2 mb-4">
                    <span class="text-sm text-gray-500">{formatDate(post.published_at)}</span>
                    <span class="text-gray-300">•</span>
                    <span class="text-sm text-gray-600">{post.user?.name || '匿名用户'}</span>
                  </div>

                  <h2 class="text-2xl font-bold text-gray-900 mb-3">
                    <a href={`/blog/${post.slug}`} class="hover:text-teal-600 transition-colors duration-200">
                      {post.title}
                    </a>
                  </h2>

                  <p class="text-gray-600 mb-4 leading-relaxed">{post.excerpt}</p>

                  {/* 标签 */}
                  {post.tags && post.tags.length > 0 && (
                    <div class="flex flex-wrap gap-2 mb-4">
                      {post.tags.map((tag) => (
                        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-teal-100 text-teal-800">{tag.name}</span>
                      ))}
                    </div>
                  )}

                  <div class="flex items-center justify-between">
                    <a href={`/blog/${post.slug}`} class="text-teal-600 hover:text-teal-800 font-medium">
                      阅读全文 →
                    </a>
                  </div>
                </div>
              </article>
            ))}
          </div>

          {/* 分页 */}
          {totalPages() > 1 && (
            <div class="mt-8 flex justify-center">
              <nav class="flex items-center space-x-2">
                {/* 上一页 */}
                {hasPrevPage() && (
                  <button onClick={() => goToPage(currentPage() - 1)} class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50">
                    上一页
                  </button>
                )}

                {/* 页码 */}
                {Array.from({ length: totalPages() }, (_, i) => i + 1).map((page) => (
                  <button
                    onClick={() => goToPage(page)}
                    class={`px-3 py-2 text-sm font-medium rounded-md ${page === currentPage() ? 'bg-teal-600 text-white' : 'text-gray-500 bg-white border border-gray-300 hover:bg-gray-50'}`}
                  >
                    {page}
                  </button>
                ))}

                {/* 下一页 */}
                {hasNextPage() && (
                  <button onClick={() => goToPage(currentPage() + 1)} class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50">
                    下一页
                  </button>
                )}
              </nav>
            </div>
          )}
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
