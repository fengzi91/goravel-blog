import { Link } from 'inertia-adapter-solid'
import { ParentProps } from 'solid-js'
import { Header } from './header'

export default function Layout(props: ParentProps) {
  return (
    <>
      {/* <Header /> */}
      <main>{props.children}</main>
    </>
  )
}
