/// <reference types="vite/client" />
import 'vue-router'

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, Record<string, never>, unknown>
  export default component
}

declare global {
  interface ImportMetaEnv {
    readonly VITE_SERVER_SIGNING_PUBLIC_KEY?: string
    readonly VITE_API_BASE_URL?: string
    readonly VITE_DEV_API_BASE?: string
  }

  interface ImportMeta {
    readonly env: ImportMetaEnv
  }
}

declare module 'vue-router' {
  interface RouteMeta {
    title?: string
    requiresAuth?: boolean
  }
}

export {}
