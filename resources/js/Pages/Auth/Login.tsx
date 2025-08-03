import { createSignal } from 'solid-js'
import { router } from 'inertia-adapter-solid'

export default function Login(props: any) {
  const [email, setEmail] = createSignal('')
  const [password, setPassword] = createSignal('')
  const [isSubmitting, setIsSubmitting] = createSignal(false)
  const [errors, setErrors] = createSignal({})

  // 处理表单提交
  const handleSubmit = (e) => {
    e.preventDefault()
    setIsSubmitting(true)
    setErrors({})

    router.post(
      '/login',
      {
        email: email(),
        password: password(),
      },
      {
        onSuccess: () => {
          setIsSubmitting(false)
        },
        onError: (errors) => {
          setErrors(errors)
          setIsSubmitting(false)
        },
      }
    )
  }

  return (
    <>
      <div class="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
        <div class="sm:mx-auto sm:w-full sm:max-w-md">
          <div class="text-center">
            <a href="/" class="text-3xl font-bold text-gray-900 hover:text-teal-600">
              我的博客
            </a>
          </div>
          <h2 class="mt-6 text-center text-3xl font-extrabold text-gray-900">登录到你的账户</h2>
          <p class="mt-2 text-center text-sm text-gray-600">
            或者{' '}
            <a href="/register" class="font-medium text-teal-600 hover:text-teal-500">
              注册新账户
            </a>
          </p>
        </div>

        <div class="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
          <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
            <form class="space-y-6" onSubmit={handleSubmit}>
              {/* 邮箱 */}
              <div>
                <label for="email" class="block text-sm font-medium text-gray-700">
                  邮箱地址
                </label>
                <div class="mt-1">
                  <input
                    id="email"
                    name="email"
                    type="email"
                    autoComplete="email"
                    required
                    value={email()}
                    onInput={(e) => setEmail(e.target.value)}
                    class={`appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm ${
                      errors().email ? 'border-red-300' : 'border-gray-300'
                    }`}
                    placeholder="请输入邮箱地址"
                  />
                </div>
                {errors().email && <p class="mt-2 text-sm text-red-600">{errors().email}</p>}
              </div>

              {/* 密码 */}
              <div>
                <label for="password" class="block text-sm font-medium text-gray-700">
                  密码
                </label>
                <div class="mt-1">
                  <input
                    id="password"
                    name="password"
                    type="password"
                    autoComplete="current-password"
                    required
                    value={password()}
                    onInput={(e) => setPassword(e.target.value)}
                    class={`appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm ${
                      errors().password ? 'border-red-300' : 'border-gray-300'
                    }`}
                    placeholder="请输入密码"
                  />
                </div>
                {errors().password && <p class="mt-2 text-sm text-red-600">{errors().password}</p>}
              </div>

              {/* 提交按钮 */}
              <div>
                <button
                  type="submit"
                  disabled={isSubmitting()}
                  class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-teal-600 hover:bg-teal-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-teal-500 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {isSubmitting() ? '登录中...' : '登录'}
                </button>
              </div>
            </form>

            <div class="mt-6">
              <div class="relative">
                <div class="absolute inset-0 flex items-center">
                  <div class="w-full border-t border-gray-300" />
                </div>
                <div class="relative flex justify-center text-sm">
                  <span class="px-2 bg-white text-gray-500">或者</span>
                </div>
              </div>

              <div class="mt-6">
                <a
                  href="/"
                  class="w-full flex justify-center py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                >
                  返回首页
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>
    </>
  )
}
