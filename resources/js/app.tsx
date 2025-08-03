import '../css/app.css'

import { createInertiaApp } from 'inertia-adapter-solid'
import { render } from 'solid-js/web'
import Layout from './Layouts/Layout'

createInertiaApp({
  resolve(name) {
    // @ts-ignore
    const pages = import.meta.glob('./Pages/**/*.tsx', { eager: true })
    console.log(pages, 'pages', name)
    let page = pages[`./Pages/${name}.tsx`]
    page.default.layout = page.default.layout || ((page: any) => <Layout {...page} />)
    return page
  },
  setup({ el, App, props }) {
    render(() => <App {...props} />, el)
  },
})
