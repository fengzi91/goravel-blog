import { createSignal, createEffect } from 'solid-js'
import { router } from 'inertia-adapter-solid'

export default function BlogEdit(props: any) {
  const [title, setTitle] = createSignal('')
  const [content, setContent] = createSignal('')
  const [excerpt, setExcerpt] = createSignal('')
  const [selectedTags, setSelectedTags] = createSignal([])
  const [isSubmitting, setIsSubmitting] = createSignal(false)
  const [errors, setErrors] = createSignal<any>({})

  const post = props.post || {}
  const tags = props.tags || []

  // 初始化表单数据
  createEffect(() => {
    if (post) {
      setTitle(post.title || '')
      setContent(post.content || '')
      setExcerpt(post.excerpt || '')
      setSelectedTags(post.tags?.map((tag: any) => tag.id) || [])
    }
  })

  // 处理标签选择
  const toggleTag = (tagId: any) => {
    const current = selectedTags()
    if (current.includes(tagId)) {
      setSelectedTags(current.filter((id) => id !== tagId))
    } else {
      setSelectedTags([...current, tagId])
    }
  }

  // 处理表单提交
  const handleSubmit = (e: any) => {
    e.preventDefault()
    setIsSubmitting(true)
    setErrors({})

    router.put(
      `/blog/${post.slug}`,
      {
        title: title(),
        content: content(),
        excerpt: excerpt(),
        tags: selectedTags(),
      },
      {
        onSuccess: () => {
          setIsSubmitting(false)
        },
        onError: (errors: any) => {
          setErrors(errors)
          setIsSubmitting(false)
        },
      }
    )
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
              </div>
            </div>
          </div>
        </header>

        {/* 主要内容 */}
        <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div class="bg-white rounded-lg shadow-md p-8">
            <div class="mb-8">
              <h1 class="text-3xl font-bold text-gray-900">编辑文章</h1>
              <p class="text-gray-600 mt-2">修改你的文章内容</p>
            </div>

            <form onSubmit={handleSubmit} class="space-y-6">
              {/* 标题 */}
              <div>
                <label for="title" class="block text-sm font-medium text-gray-700 mb-2">
                  文章标题 *
                </label>
                <input
                  type="text"
                  id="title"
                  value={title()}
                  onInput={(e) => setTitle(e.target.value)}
                  class={`w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-teal-500 focus:border-teal-500 ${
                    errors().title ? 'border-red-300' : 'border-gray-300'
                  }`}
                  placeholder="输入文章标题..."
                />
                {errors().title && <p class="mt-1 text-sm text-red-600">{errors().title}</p>}
              </div>

              {/* 摘要 */}
              <div>
                <label for="excerpt" class="block text-sm font-medium text-gray-700 mb-2">
                  文章摘要
                </label>
                <textarea
                  id="excerpt"
                  value={excerpt()}
                  onInput={(e) => setExcerpt(e.target.value)}
                  rows="3"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-teal-500 focus:border-teal-500"
                  placeholder="输入文章摘要..."
                />
              </div>

              {/* 内容 */}
              <div>
                <label for="content" class="block text-sm font-medium text-gray-700 mb-2">
                  文章内容 *
                </label>
                <textarea
                  id="content"
                  value={content()}
                  onInput={(e) => setContent(e.target.value)}
                  rows="15"
                  class={`w-full px-3 py-2 border rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-teal-500 focus:border-teal-500 ${
                    errors().content ? 'border-red-300' : 'border-gray-300'
                  }`}
                  placeholder="输入文章内容，支持 Markdown 格式..."
                />
                {errors().content && <p class="mt-1 text-sm text-red-600">{errors().content}</p>}
                <p class="mt-2 text-sm text-gray-500">支持 Markdown 格式，可以使用 # ## ### 等标题，- 列表等</p>
              </div>

              {/* 标签 */}
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">选择标签</label>
                <div class="flex flex-wrap gap-2">
                  {tags.map((tag: any) => (
                    <button
                      type="button"
                      onClick={() => toggleTag(tag.id)}
                      class={`px-3 py-1 rounded-full text-sm font-medium transition-colors duration-200 ${
                        selectedTags().includes(tag.id) ? 'bg-teal-600 text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                      }`}
                    >
                      {tag.name}
                    </button>
                  ))}
                </div>
              </div>

              {/* 提交按钮 */}
              <div class="flex items-center justify-between pt-6 border-t border-gray-200">
                <div class="flex space-x-4">
                  <a href={`/blog/${post.slug}`} class="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50 transition-colors duration-200">
                    取消
                  </a>
                  <a href="/" class="px-4 py-2 text-gray-600 border border-gray-300 rounded-md hover:bg-gray-50 transition-colors duration-200">
                    返回首页
                  </a>
                </div>
                <button
                  type="submit"
                  disabled={isSubmitting()}
                  class="px-6 py-2 bg-teal-600 text-white rounded-md hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
                >
                  {isSubmitting() ? '更新中...' : '更新文章'}
                </button>
              </div>
            </form>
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
