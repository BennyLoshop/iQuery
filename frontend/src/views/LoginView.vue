<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NForm,
  NFormItem,
  NInput,
  useMessage,
  type FormInst,
  type FormRules,
} from 'naive-ui'
import { ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const message = useMessage()

const formRef = ref<FormInst | null>(null)
const loading = ref(false)
const form = reactive({
  username: '',
  password: '',
})

const rules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: ['input', 'blur'] }],
  password: [{ required: true, message: '请输入密码', trigger: ['input', 'blur'] }],
}

async function submit(): Promise<void> {
  if (!formRef.value || loading.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }
  loading.value = true
  try {
    await auth.login(form.username.trim(), form.password)
    message.success('登录成功')
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    const target = redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.startsWith('/login') ? redirect : '/admin'
    await router.replace(target)
  } catch (error) {
    message.error(error instanceof ApiError ? error.message : '登录失败，请稍后重试')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-panel">
      <div class="login-brand">
        <span>中育新问卷</span>
      </div>
      <n-card>
        <h1 class="login-title">管理端登录</h1>
        <p class="login-subtitle">使用配置文件中设置的管理员账号登录</p>
        <n-form
          ref="formRef"
          :model="form"
          :rules="rules"
          label-placement="top"
          size="large"
          @keyup.enter="submit"
        >
          <n-form-item label="用户名" path="username">
            <n-input v-model:value="form.username" placeholder="请输入用户名" autocomplete="username" />
          </n-form-item>
          <n-form-item label="密码" path="password">
            <n-input
              v-model:value="form.password"
              type="password"
              show-password-on="click"
              placeholder="请输入密码"
              autocomplete="current-password"
            />
          </n-form-item>
        </n-form>
        <n-button type="primary" block size="large" :loading="loading" @click="submit">登录</n-button>
        <p class="login-hint">填写者无需登录，打开问卷链接即可直接填写。</p>
      </n-card>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 24px 16px;
}

.login-panel {
  width: 100%;
  max-width: 420px;
}

.login-brand {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 22px;
}

.login-title {
  margin: 0;
  color: #1f2430;
  font-size: 24px;
  font-weight: 600;
}

.login-subtitle {
  margin: 8px 0 24px;
  color: #7b8292;
  font-size: 14px;
  line-height: 1.6;
}

.login-hint {
  margin: 18px 0 0;
  color: #9aa0ad;
  font-size: 12px;
  line-height: 1.6;
  text-align: center;
}
</style>
