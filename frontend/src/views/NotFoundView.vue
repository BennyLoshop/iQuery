<script setup lang="ts">
import { NButton, NResult } from 'naive-ui'
</script>

<template>
  <div class="not-found-page">
    <n-result status="404" title="页面不存在" description="请检查链接是否正确，或返回问卷管理首页。">
      <template #footer>
        <router-link to="/admin">
          <n-button type="primary">返回管理端</n-button>
        </router-link>
      </template>
    </n-result>
  </div>
</template>

<style scoped>
.not-found-page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 24px;
}
</style>
