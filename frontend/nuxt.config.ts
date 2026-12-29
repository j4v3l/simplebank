export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  ssr: false,
  devtools: { enabled: false },
  telemetry: false,
  modules: ['@nuxt/eslint'],
  vite: {
    plugins: [{
      // Nuxt 4.7 sets the legacy flag for both client and server builds.
      name: 'nuxt-css-sourcemaps',
      config(config) {
        const css = config.css?.devSourcemap
        if (css === undefined) return
        delete config.css?.devSourcemap
        const maps = config.dev?.sourcemap
        if (typeof maps !== 'boolean' && maps?.css === undefined) {
          return { dev: { sourcemap: { css } } }
        }
      },
    }],
  },
  runtimeConfig: { apiProxyTarget: 'http://localhost:8080' },
  css: [
    '@fontsource-variable/space-grotesk',
    '@fontsource-variable/urbanist',
    '@fontsource-variable/plus-jakarta-sans',
    '~/assets/base.css',
    '~/assets/finance.css',
  ],
  app: {
    head: {
      title: 'SimpleBank',
      htmlAttrs: { lang: 'en' },
      link: [{ rel: 'icon', type: 'image/svg+xml', href: '/mark.svg' }],
      meta: [{ name: 'theme-color', content: '#062f28' }],
    },
  },
})
