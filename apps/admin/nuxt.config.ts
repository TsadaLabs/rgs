import { writeFileSync } from 'node:fs'

export default defineNuxtConfig({
  ssr: false,
  compatibilityDate: '2026-01-01',
  devtools: { enabled: false },
  app: { head: { title: 'Open RGS · Round desk', htmlAttrs: { lang: 'en' } } },
  hooks: {
    'vite:extendConfig'(config, { isClient }) {
      if (!isClient || process.env.RGS_BUILD_NOTICES !== '1') return
      config.plugins ||= []
      config.plugins.push({
        name: 'open-rgs-client-inventory',
        apply: 'build',
        generateBundle(_, bundle) {
          const paths = new Set<string>()
          for (const file of Object.values(bundle)) {
            if (file.type !== 'chunk') continue
            for (const id of Object.keys(file.modules)) {
              const offset = id.indexOf('node_modules/')
              if (offset >= 0) paths.add(id.slice(offset).split('?')[0]!)
            }
          }
          // Build input only. Never put source maps or absolute paths in public/.
          writeFileSync('/tmp/rgs-client-modules.json', JSON.stringify([...paths].sort()))
        }
      })
    }
  }
})
