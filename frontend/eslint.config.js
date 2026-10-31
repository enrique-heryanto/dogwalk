import js from '@eslint/js'
import { defineConfig, globalIgnores } from 'eslint/config'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import globals from 'globals'
import tseslint from 'typescript-eslint'

// Import boundaries (documentation/frontend-architecture.md, Rules 1):
// shared folders -> features -> app, never backwards or sideways.
const restrictImports = (message) => ({
  'no-restricted-imports': [
    'error',
    { patterns: [{ group: ['@/features/**', '@/app/**'], message }] },
  ],
})

export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactHooks.configs.flat.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      ecmaVersion: 2023,
      globals: globals.browser,
    },
  },
  {
    files: ['src/features/**'],
    rules: restrictImports(
      "Features don't import other features or app/. Import your own feature's files relatively; compose features in app/routes.",
    ),
  },
  {
    files: [
      'src/components/**',
      'src/config/**',
      'src/constants/**',
      'src/hooks/**',
      'src/lib/**',
      'src/types/**',
      'src/utils/**',
    ],
    rules: restrictImports("Shared code can't depend on features/ or app/."),
  },
])
