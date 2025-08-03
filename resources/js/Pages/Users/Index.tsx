import Layout from '@/Layouts/Layout'
import { Link } from 'inertia-adapter-solid'
import { For } from 'solid-js'

export default function Index(props: { users: any[] }) {
  return (
    <div class="container mx-auto">
      <div class="flex justify-between items-center">
        <div class="text-lg font-bold">用户列表</div>
        <Link href="/users/create">创建用户</Link>
      </div>
      <div>
        <For each={props.users}>
          {(user) => (
            <div class="flex items-center gap-x-2">
              <div class="rounded-full w-10 h-10 bg-gray-300 flex items-center justify-center">{user.avatar.slice(0, 2)}</div>
              <Link href={`/users/${user.id}`}>
                {user.name} - {user.id}
              </Link>
            </div>
          )}
        </For>
      </div>
    </div>
  )
}

Index.layout = (props: any) => <Layout {...props} />
