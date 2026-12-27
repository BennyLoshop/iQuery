<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NDropdown,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  useDialog,
  useMessage,
  type DropdownOption,
} from 'naive-ui'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const dialog = useDialog()
const message = useMessage()

const options = computed<DropdownOption[]>(() => [
  {
    key: 'logout',
    label: '退出登录',
  },
])

function handleSelect(key: string | number): void {
  if (key !== 'logout') return
  dialog.warning({
    title: '退出登录',
    content: '确定要退出当前管理端账号吗？',
    positiveText: '退出登录',
    negativeText: '取消',
    onPositiveClick: async () => {
      await auth.logout()
      message.success('已退出登录')
      await router.replace({ name: 'login' })
    },
  })
}

const userLabel = computed(() => auth.user?.username || '管理员')
</script>

<template>
  <n-layout class="admin-shell">
    <n-layout-header bordered class="admin-header">
      <div class="admin-header-inner">
        <router-link to="/admin" class="brand" aria-label="中育新问卷首页">
          <span>中育新问卷</span>
        </router-link>
        <n-dropdown :options="options" trigger="click" @select="handleSelect">
          <n-button quaternary>{{ userLabel }}</n-button>
        </n-dropdown>
      </div>
    </n-layout-header>
    <n-layout-content class="admin-content" content-style="padding: 26px 16px 56px;">
      <div class="page-container">
        <router-view />
      </div>
    </n-layout-content>
  </n-layout>
</template>
