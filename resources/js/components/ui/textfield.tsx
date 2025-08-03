import { cn } from '@/libs/cn'
import { Component } from 'solid-js'

const TextField: Component<{
  name: string
  id: string
  placeholder: string
  class?: string
}> = (props) => {
  return (
    <input
      type="text"
      name={props.name}
      id={props.id}
      class={cn(
        'w-full rounded-lg border px-3 py-2 text-sm font-normal placeholder:text-gray-300 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary dark:placeholder:text-gray-500 dark:focus:border-primary border-gray-200 bg-white text-gray-800 dark:border-gray-500 dark:bg-gray-800 dark:text-gray-100 mt-1',
        props.class
      )}
    />
  )
}

export default TextField
