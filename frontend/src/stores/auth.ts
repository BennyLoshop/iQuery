import { defineStore } from 'pinia'
import { api } from '@/api/client'
import type { AdminInfo } from '@/types'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as AdminInfo | null,
  }),
  actions: {
    async login(username: string, password: string): Promise<AdminInfo> {
      this.user = await api.login(username, password)
      return this.user
    },
    async fetchMe(): Promise<AdminInfo> {
      this.user = await api.me()
      return this.user
    },
    clear(): void {
      this.user = null
    },
    async logout(): Promise<void> {
      try {
        await api.logout()
      } catch {
        // The local signing session is cleared in the API client even when the
        // network request fails, so logging out remains safe and predictable.
      } finally {
        this.user = null
      }
    },
  },
})
