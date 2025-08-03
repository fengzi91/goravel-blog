import { defineConfig } from 'vite'
import laravel from 'laravel-vite-plugin'
import solid from 'vite-plugin-solid'
export default defineConfig({
  plugins: [
    laravel({
      input: 'resources/js/app.tsx',
      ssr: 'resources/js/ssr.tsx',
      refresh: true,
    }),
    solid(),
  ],
})
