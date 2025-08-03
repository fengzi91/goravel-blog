import { router, useForm } from 'inertia-adapter-solid'
import { createSignal } from 'solid-js'
export default function Create() {
  const [form, setForm] = useForm({
    name: '',
    avatar: '',
  })

  function handleChange(e: any) {
    const key = e.target.id
    const value = e.target.value
    setForm((data) => ({
      ...data,
      [key]: value,
    }))
  }

  function handleSubmit(e: any) {
    e.preventDefault()
    form.post('/users', {
      onSuccess: () => {
        router.visit('/users')
      },
    })
  }

  return (
    <div class="container mx-auto">
      <form onSubmit={handleSubmit}>
        <label for="name">Name:</label>
        <input id="name" value={form.name} onChange={handleChange} class="border border-gray-300 rounded-md p-2" />
        <label for="avatar">Avatar:</label>
        <input id="avatar" value={form.avatar} onChange={handleChange} class="border border-gray-300 rounded-md p-2" />
        <button type="submit" class="bg-blue-500 text-white px-4 py-2 rounded-md">
          提交
        </button>
      </form>
    </div>
  )
}
