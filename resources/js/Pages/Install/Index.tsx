import TextField from '@/components/ui/textfield'
import { useForm } from 'inertia-adapter-solid'

export default function Index() {
  const [form, setForm] = useForm(
    {
      name: '',
      password: '',
    },
    {
      resetOnSuccess: true,
    }
  )

  const handleSubmit = (e: SubmitEvent) => {
    e.preventDefault()
    form.post('/install', {
      onSuccess: () => {
        console.log('success')
      },
    })
  }

  return (
    <div class="flex h-[calc(100vh-3rem)] items-center justify-center bg-neutral-100">
      <div class="w-full max-w-md rounded-lg bg-white p-4 shadow-md">
        <h1 class="text-2xl font-bold">创建管理员账号</h1>
        <form onSubmit={handleSubmit} class="mt-6">
          <div class="mb-4">
            <label for="name" class="block text-sm font-medium text-gray-700">
              账号
            </label>
            <TextField name="name" id="name" placeholder="账号" />
          </div>
          <div class="mb-4">
            <label for="name" class="block text-sm font-medium text-gray-700">
              密码
            </label>
            <TextField name="name" id="name" placeholder="密码" />
          </div>
          <div class="mt-6">
            <button type="submit" class="w-full rounded-md bg-primary px-3 py-1.5 text-sm font-medium text-white hover:bg-primary/90">
              创建
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
