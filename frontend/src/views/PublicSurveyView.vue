<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NResult,
  NSpin,
  NTag,
} from 'naive-ui'
import { ApiError, api } from '@/api/client'
import SurveyForm from '@/components/SurveyForm.vue'
import type { AnswerInput, PublicSurvey, SubmitResult } from '@/types'

const route = useRoute()
const code = computed(() => String(route.params.code || ''))

const loading = ref(true)
const errorCode = ref('')
const errorMessage = ref('')
const survey = ref<PublicSurvey | null>(null)
const submitting = ref(false)
const submitError = ref('')
const result = ref<SubmitResult | null>(null)
const surveyFormRef = ref<{ clearDraft: () => void } | null>(null)
let startedAt = 0

const errorStatus = computed<'404' | 'warning' | 'info' | 'error'>(() => {
  if (errorCode.value === 'SURVEY_NOT_FOUND') return '404'
  if (errorCode.value === 'SURVEY_CLOSED') return 'warning'
  if (errorCode.value === 'SURVEY_NOT_STARTED') return 'info'
  return 'error'
})

const errorTitle = computed(() => {
  switch (errorCode.value) {
    case 'SURVEY_NOT_FOUND':
      return '问卷不存在'
    case 'SURVEY_CLOSED':
      return '问卷已停止收集'
    case 'SURVEY_NOT_STARTED':
      return '问卷尚未开始'
    default:
      return '问卷加载失败'
  }
})

const hasRequired = computed(() => survey.value?.questions.some((question) => question.required) ?? false)

function setPageError(code: string, message: string): void {
  errorCode.value = code
  errorMessage.value = message
  result.value = null
}

async function load(): Promise<void> {
  loading.value = true
  errorCode.value = ''
  errorMessage.value = ''
  submitError.value = ''
  result.value = null
  survey.value = null
  document.title = '填写问卷'
  try {
    const data = await api.getPublicSurvey(code.value)
    survey.value = data
    startedAt = performance.now()
    document.title = data.title || '填写问卷'
  } catch (error) {
    if (error instanceof ApiError) {
      if (
        error.code === 'SURVEY_NOT_FOUND' ||
        error.code === 'SURVEY_CLOSED' ||
        error.code === 'SURVEY_NOT_STARTED'
      ) {
        setPageError(error.code, error.message)
      } else {
        setPageError('LOAD_FAILED', error.message)
      }
    } else {
      setPageError('LOAD_FAILED', '加载问卷失败，请稍后重试')
    }
  } finally {
    loading.value = false
  }
}

async function handleSubmit(answers: AnswerInput[]): Promise<void> {
  if (!survey.value || submitting.value) return
  submitting.value = true
  submitError.value = ''
  try {
    const submission = await api.submitPublic(code.value, answers, performance.now() - startedAt)
    surveyFormRef.value?.clearDraft()
    result.value = submission
    window.scrollTo({ top: 0, behavior: 'smooth' })
  } catch (error) {
    if (error instanceof ApiError) {
      if (
        error.code === 'SURVEY_CLOSED' ||
        error.code === 'SURVEY_NOT_FOUND' ||
        error.code === 'SURVEY_NOT_STARTED'
      ) {
        setPageError(error.code, error.message)
      } else {
        submitError.value = error.message
      }
    } else {
      submitError.value = '提交失败，请稍后重试'
    }
  } finally {
    submitting.value = false
  }
}

watch(
  code,
  () => {
    void load()
  },
  { immediate: true },
)
</script>

<template>
  <div class="public-page">
    <div class="public-container">
      <n-card v-if="loading">
        <div class="loading-box">
          <n-spin size="large" />
          <p>正在加载问卷…</p>
        </div>
      </n-card>

      <n-card v-else-if="errorCode">
        <n-result :status="errorStatus" :title="errorTitle" :description="errorMessage">
          <template v-if="errorCode === 'LOAD_FAILED'" #footer>
            <n-button type="primary" @click="load">重新加载</n-button>
          </template>
        </n-result>
      </n-card>

      <n-card v-else-if="result">
        <n-result status="success" title="提交成功" :description="result.thankYouText">
          <template #footer>
            <div class="receipt">
              <div>提交编号：{{ result.submissionId }}</div>
              <div>您可以关闭本页面了</div>
            </div>
          </template>
        </n-result>
      </n-card>

      <n-card v-else-if="survey">
        <header class="survey-head">
          <h1 class="survey-title">{{ survey.title }}</h1>
          <p v-if="survey.description" class="survey-description">{{ survey.description }}</p>
          <div class="survey-meta">
            <n-tag size="small" type="info">共 {{ survey.questions.length }} 题</n-tag>
            <span v-if="hasRequired">带 * 的题目为必答题</span>
          </div>
        </header>
        <n-alert
          v-if="submitError"
          type="error"
          closable
          class="submit-error"
          @close="submitError = ''"
        >
          {{ submitError }}
        </n-alert>
        <survey-form
          ref="surveyFormRef"
          :survey="survey"
          :draft-key="code"
          :submitting="submitting"
          @submit="handleSubmit"
        />
      </n-card>
    </div>

    <div class="public-footer">Loshop Studio (c) 2026-2027</div>
  </div>
</template>

<style scoped>
.loading-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  padding: 64px 0;
  color: #7b8292;
  font-size: 13px;
}

.survey-head {
  margin-bottom: 26px;
  padding-bottom: 20px;
  border-bottom: 1px solid #eef0f4;
}

.survey-title {
  margin: 0;
  color: #1f2430;
  font-size: 26px;
  font-weight: 650;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.survey-description {
  margin: 12px 0 0;
  color: #5f6674;
  font-size: 14px;
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.survey-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  margin-top: 16px;
  color: #9aa0ad;
  font-size: 12px;
}

.submit-error {
  margin-bottom: 18px;
}

.receipt {
  color: #7b8292;
  font-size: 13px;
  line-height: 1.9;
  word-break: break-all;
}

@media (max-width: 640px) {
  .survey-title {
    font-size: 22px;
  }
}
</style>
