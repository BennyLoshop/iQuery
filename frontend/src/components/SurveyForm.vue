<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NCheckbox,
  NCheckboxGroup,
  NEmpty,
  NInput,
  NRate,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
  NTag,
} from 'naive-ui'
import type { AnswerInput, PublicSurvey, Question } from '@/types'

interface DraftAnswer {
  optionIds: string[]
  text: string
  rating: number | null
  otherSelected: boolean
  otherText: string
}

const props = withDefaults(
  defineProps<{
    survey: PublicSurvey
    preview?: boolean
    submitting?: boolean
    draftKey?: string
  }>(),
  { preview: false, submitting: false, draftKey: '' },
)
const emit = defineEmits<{ (event: 'submit', answers: AnswerInput[]): void }>()

const OTHER_VALUE = '__other__'
const answers = reactive<Record<string, DraftAnswer>>({})
const errors = reactive<Record<string, string>>({})
const formError = ref('')

interface StoredDraft {
  version?: number
  savedAt?: number
  answers?: Record<string, Partial<DraftAnswer>>
}

let draftReady = false
let draftSuppressed = false
let draftSaveTimer: number | undefined

function emptyAnswer(): DraftAnswer {
  return {
    optionIds: [],
    text: '',
    rating: null,
    otherSelected: false,
    otherText: '',
  }
}

function draftStorageKey(): string {
  return `iquery.survey.draft.v1:${props.draftKey}`
}

function sanitizeDraftAnswer(question: Question, raw: Partial<DraftAnswer>): DraftAnswer {
  const base = emptyAnswer()
  const storedOptionIds = Array.isArray(raw.optionIds)
    ? raw.optionIds.filter((value): value is string => typeof value === 'string')
    : []
  const validOptionIds = new Set(question.options.map((option) => option.id))
  const selected = [...new Set(storedOptionIds)].filter((id) => validOptionIds.has(id))
  const text = typeof raw.text === 'string' ? raw.text : ''
  const storedRating =
    typeof raw.rating === 'number' && Number.isFinite(raw.rating) ? Math.round(raw.rating) : null
  const otherSelected = raw.otherSelected === true
  const otherText = typeof raw.otherText === 'string' ? raw.otherText : ''

  switch (question.type) {
    case 'single':
    case 'select': {
      const allowOther = question.type === 'single' && question.allowOther
      const useOther = allowOther && otherSelected
      return {
        ...base,
        optionIds: useOther ? [] : selected.slice(0, 1),
        otherSelected: useOther,
        otherText: useOther ? otherText : '',
      }
    }
    case 'multiple': {
      const useOther = question.allowOther && otherSelected
      return {
        ...base,
        optionIds: selected,
        otherSelected: useOther,
        otherText: useOther ? otherText : '',
      }
    }
    case 'text':
    case 'textarea':
      return { ...base, text }
    case 'rating': {
      const rating =
        storedRating !== null && storedRating >= 1 && storedRating <= question.ratingScale
          ? storedRating
          : null
      return { ...base, rating }
    }
    default:
      return base
  }
}

function restoreDraft(): void {
  if (props.preview || !props.draftKey) return
  let stored: StoredDraft
  try {
    const raw = localStorage.getItem(draftStorageKey())
    if (!raw) return
    stored = JSON.parse(raw) as StoredDraft
  } catch {
    try {
      localStorage.removeItem(draftStorageKey())
    } catch {
      // Storage can be unavailable in private browsing or restricted contexts.
    }
    return
  }
  if (!stored || typeof stored.answers !== 'object' || stored.answers === null) return
  for (const question of props.survey.questions) {
    const rawAnswer = stored.answers[question.id]
    if (rawAnswer && typeof rawAnswer === 'object') {
      answers[question.id] = sanitizeDraftAnswer(question, rawAnswer)
    }
  }
}

function persistDraftNow(): void {
  if (draftSuppressed || props.preview || !props.draftKey) return
  try {
    const hasAnswer = props.survey.questions.some((question) => isAnswered(question))
    if (!hasAnswer) {
      localStorage.removeItem(draftStorageKey())
      return
    }
    const draft: StoredDraft = {
      version: 1,
      savedAt: Date.now(),
      answers,
    }
    localStorage.setItem(draftStorageKey(), JSON.stringify(draft))
  } catch {
    // Draft persistence is best-effort; never block filling the survey.
  }
}

function flushDraft(): void {
  if (draftSaveTimer !== undefined) {
    window.clearTimeout(draftSaveTimer)
    draftSaveTimer = undefined
  }
  if (draftReady) persistDraftNow()
}

function clearDraft(): void {
  draftSuppressed = true
  if (draftSaveTimer !== undefined) {
    window.clearTimeout(draftSaveTimer)
    draftSaveTimer = undefined
  }
  if (props.preview || !props.draftKey) return
  try {
    localStorage.removeItem(draftStorageKey())
  } catch {
    // Ignore unavailable storage.
  }
}

function initialize(): void {
  draftReady = false
  draftSuppressed = false
  if (draftSaveTimer !== undefined) {
    window.clearTimeout(draftSaveTimer)
    draftSaveTimer = undefined
  }
  for (const key of Object.keys(answers)) delete answers[key]
  for (const key of Object.keys(errors)) delete errors[key]
  formError.value = ''
  for (const question of props.survey.questions) {
    answers[question.id] = emptyAnswer()
  }
  restoreDraft()
  void nextTick(() => {
    draftReady = true
  })
}

watch(() => props.survey, initialize, { immediate: true })
watch(
  answers,
  () => {
    if (!draftReady || draftSuppressed || props.preview || !props.draftKey) return
    if (draftSaveTimer !== undefined) window.clearTimeout(draftSaveTimer)
    draftSaveTimer = window.setTimeout(() => {
      draftSaveTimer = undefined
      persistDraftNow()
    }, 250)
  },
  { deep: true },
)

function handlePageHide(): void {
  flushDraft()
}

function handleVisibilityChange(): void {
  if (document.visibilityState === 'hidden') flushDraft()
}

onMounted(() => {
  window.addEventListener('pagehide', handlePageHide)
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onBeforeUnmount(() => {
  window.removeEventListener('pagehide', handlePageHide)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  flushDraft()
})

function answerOf(question: Question): DraftAnswer {
  if (!answers[question.id]) {
    answers[question.id] = emptyAnswer()
  }
  return answers[question.id]
}

function clearError(questionId: string): void {
  delete errors[questionId]
  formError.value = ''
}

function singleValue(question: Question): string | null {
  const answer = answerOf(question)
  if (question.allowOther && answer.otherSelected) return OTHER_VALUE
  return answer.optionIds[0] ?? null
}

function setSingle(question: Question, value: string | number | null): void {
  const answer = answerOf(question)
  if (value === null || value === undefined || value === '') {
    answer.optionIds = []
    answer.otherSelected = false
    answer.otherText = ''
  } else if (String(value) === OTHER_VALUE) {
    answer.optionIds = []
    answer.otherSelected = true
  } else {
    answer.optionIds = [String(value)]
    answer.otherSelected = false
    answer.otherText = ''
  }
  clearError(question.id)
}

function multipleValues(question: Question): string[] {
  const answer = answerOf(question)
  const values = [...answer.optionIds]
  if (answer.otherSelected) values.push(OTHER_VALUE)
  return values
}

function setMultiple(question: Question, values: Array<string | number>): void {
  const answer = answerOf(question)
  const normalized = values.map(String)
  answer.optionIds = normalized.filter((value) => value !== OTHER_VALUE)
  answer.otherSelected = normalized.includes(OTHER_VALUE)
  if (!answer.otherSelected) answer.otherText = ''
  clearError(question.id)
}

function setSelect(question: Question, value: string | number | null): void {
  const answer = answerOf(question)
  answer.optionIds = value === null || value === undefined || value === '' ? [] : [String(value)]
  clearError(question.id)
}

function setRating(question: Question, value: number | null): void {
  answerOf(question).rating = value
  clearError(question.id)
}

function selectionHint(question: Question): string {
  const parts: string[] = []
  const minimum = Math.max(question.required ? 1 : 0, question.validation.minSelected ?? 0)
  const capacity = question.options.length + (question.allowOther ? 1 : 0)
  const maximum = Math.min(question.validation.maxSelected ?? capacity, capacity)
  if (minimum > 0) parts.push(`至少选 ${minimum} 项`)
  if (question.validation.maxSelected !== null && maximum < capacity) parts.push(`最多选 ${maximum} 项`)
  return parts.join(' · ')
}

function charLength(value: string): number {
  return Array.from(value).length
}

function isAnswered(question: Question): boolean {
  const answer = answerOf(question)
  switch (question.type) {
    case 'single':
    case 'select':
      return answer.optionIds.length + (answer.otherSelected ? 1 : 0) > 0
    case 'multiple':
      return answer.optionIds.length + (answer.otherSelected ? 1 : 0) > 0
    case 'text':
    case 'textarea':
      return answer.text.trim().length > 0
    case 'rating':
      return answer.rating !== null
  }
}

function validate(): boolean {
  let valid = true
  let hasAnyAnswer = false
  for (let index = 0; index < props.survey.questions.length; index += 1) {
    const question = props.survey.questions[index]
    const answer = answerOf(question)
    let message = ''
    const prefix = `第 ${index + 1} 题：`

    switch (question.type) {
      case 'single':
      case 'select': {
        const total = answer.optionIds.length + (question.allowOther && answer.otherSelected ? 1 : 0)
        if (total === 0) {
          if (question.required) message = prefix + '此题为必答题'
        } else if (total > 1) {
          message = prefix + '只能选择一个选项'
        } else if (question.allowOther && answer.otherSelected) {
          const text = answer.otherText.trim()
          if (!text) message = prefix + '请填写“其它”内容'
          else if (charLength(text) > question.otherMaxLength) {
            message = `${prefix}“其它”内容不能超过 ${question.otherMaxLength} 个字`
          }
        }
        break
      }
      case 'multiple': {
        const total = answer.optionIds.length + (question.allowOther && answer.otherSelected ? 1 : 0)
        if (total === 0) {
          if (question.required) message = prefix + '此题为必答题'
          break
        }
        if (question.allowOther && answer.otherSelected) {
          const text = answer.otherText.trim()
          if (!text) message = prefix + '请填写“其它”内容'
          else if (charLength(text) > question.otherMaxLength) {
            message = `${prefix}“其它”内容不能超过 ${question.otherMaxLength} 个字`
          }
        }
        if (message) break
        const minimum = Math.max(question.required ? 1 : 0, question.validation.minSelected ?? 0)
        const capacity = question.options.length + (question.allowOther ? 1 : 0)
        const maximum = Math.min(question.validation.maxSelected ?? capacity, capacity)
        if (total < minimum) message = `${prefix}至少选择 ${minimum} 项`
        else if (total > maximum) message = `${prefix}最多选择 ${maximum} 项`
        break
      }
      case 'text':
      case 'textarea': {
        const text = answer.text.trim()
        if (!text) {
          if (question.required) message = prefix + '此题为必答题'
          break
        }
        const length = charLength(text)
        if (question.validation.minLength !== null && length < question.validation.minLength) {
          message = `${prefix}至少输入 ${question.validation.minLength} 个字`
        } else if (question.validation.maxLength !== null && length > question.validation.maxLength) {
          message = `${prefix}最多输入 ${question.validation.maxLength} 个字`
        }
        break
      }
      case 'rating': {
        if (answer.rating === null) {
          if (question.required) message = prefix + '此题为必答题'
        } else if (answer.rating < 1 || answer.rating > question.ratingScale) {
          message = `${prefix}评分必须在 1 到 ${question.ratingScale} 之间`
        }
        break
      }
    }

    if (message) {
      errors[question.id] = message
      valid = false
    } else {
      delete errors[question.id]
    }
    if (isAnswered(question)) hasAnyAnswer = true
  }

  if (valid && !hasAnyAnswer) {
    formError.value = '请至少填写一道题目'
    valid = false
  } else {
    formError.value = ''
  }
  return valid
}

function buildAnswers(): AnswerInput[] {
  return props.survey.questions.map((question) => {
    const answer = answerOf(question)
    switch (question.type) {
      case 'single':
      case 'multiple':
      case 'select':
        return {
          questionId: question.id,
          optionIds: [...answer.optionIds],
          otherSelected: question.allowOther && answer.otherSelected,
          otherText: question.allowOther && answer.otherSelected ? answer.otherText.trim() : '',
        }
      case 'text':
      case 'textarea':
        return {
          questionId: question.id,
          text: answer.text.trim(),
        }
      case 'rating':
        return {
          questionId: question.id,
          rating: answer.rating,
        }
    }
  })
}

async function handleSubmit(): Promise<void> {
  if (props.preview || props.submitting) return
  if (!validate()) {
    await nextTick()
    const firstErrorId = Object.keys(errors)[0]
    if (firstErrorId) {
      document
        .getElementById(`question-${firstErrorId}`)
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    }
    return
  }
  emit('submit', buildAnswers())
}

defineExpose({ clearDraft })
</script>

<template>
  <div class="survey-form">
    <n-empty v-if="survey.questions.length === 0" description="这份问卷还没有题目" />
    <template v-else>
      <section
        v-for="(question, index) in survey.questions"
        :id="`question-${question.id}`"
        :key="question.id"
        class="question-block"
      >
        <div class="question-title-row">
          <span class="question-index">{{ index + 1 }}.</span>
          <span class="question-title">{{ question.title }}</span>
          <span v-if="question.required" class="required-star" aria-hidden="true">*</span>
          <n-tag
            v-if="question.type === 'multiple' && selectionHint(question)"
            size="small"
            type="info"
          >
            {{ selectionHint(question) }}
          </n-tag>
          <n-tag v-if="question.allowOther" size="small">含“其它”</n-tag>
        </div>
        <p v-if="question.description" class="question-description">{{ question.description }}</p>

        <div class="question-controls">
          <template v-if="question.type === 'single'">
            <n-radio-group
              :value="singleValue(question)"
              :aria-label="question.title"
              @update:value="(value) => setSingle(question, value)"
            >
              <n-space vertical :size="10">
                <n-radio
                  v-for="option in question.options"
                  :key="option.id"
                  :value="option.id"
                  :label="option.label"
                />
                <div v-if="question.allowOther" class="other-choice">
                  <n-radio :value="OTHER_VALUE" label="其它" />
                  <n-input
                    v-if="answerOf(question).otherSelected"
                    v-model:value="answerOf(question).otherText"
                    :maxlength="question.otherMaxLength"
                    placeholder="请填写其它内容"
                    :aria-label="`第 ${index + 1} 题其它内容`"
                    @update:value="clearError(question.id)"
                  />
                </div>
              </n-space>
            </n-radio-group>
          </template>

          <template v-else-if="question.type === 'multiple'">
            <n-checkbox-group
              :value="multipleValues(question)"
              :aria-label="question.title"
              @update:value="(values) => setMultiple(question, values)"
            >
              <n-space vertical :size="10">
                <n-checkbox
                  v-for="option in question.options"
                  :key="option.id"
                  :value="option.id"
                  :label="option.label"
                />
                <div v-if="question.allowOther" class="other-choice">
                  <n-checkbox :value="OTHER_VALUE" label="其它" />
                  <n-input
                    v-if="answerOf(question).otherSelected"
                    v-model:value="answerOf(question).otherText"
                    :maxlength="question.otherMaxLength"
                    placeholder="请填写其它内容"
                    :aria-label="`第 ${index + 1} 题其它内容`"
                    @update:value="clearError(question.id)"
                  />
                </div>
              </n-space>
            </n-checkbox-group>
          </template>

          <template v-else-if="question.type === 'select'">
            <n-select
              :value="answerOf(question).optionIds[0] ?? null"
              :options="question.options.map((option) => ({ label: option.label, value: option.id }))"
              placeholder="请选择"
              clearable
              :aria-label="question.title"
              @update:value="(value) => setSelect(question, value)"
            />
          </template>

          <template v-else-if="question.type === 'text'">
            <n-input
              v-model:value="answerOf(question).text"
              :maxlength="question.validation.maxLength ?? undefined"
              :placeholder="question.required ? '请输入' : '选填'"
              :aria-label="question.title"
              @update:value="clearError(question.id)"
            />
          </template>

          <template v-else-if="question.type === 'textarea'">
            <n-input
              v-model:value="answerOf(question).text"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 8 }"
              :maxlength="question.validation.maxLength ?? undefined"
              :show-count="question.validation.maxLength !== null"
              :placeholder="question.required ? '请输入' : '选填'"
              :aria-label="question.title"
              @update:value="clearError(question.id)"
            />
          </template>

          <template v-else-if="question.type === 'rating'">
            <n-rate
              :value="answerOf(question).rating ?? undefined"
              :count="question.ratingScale"
              clearable
              :aria-label="question.title"
              @update:value="(value) => setRating(question, value)"
            />
          </template>
        </div>

        <p v-if="errors[question.id]" class="question-error" role="alert">
          {{ errors[question.id] }}
        </p>
      </section>
    </template>

    <div v-if="!preview" class="submit-area">
      <p v-if="formError" class="question-error submit-error" role="alert">{{ formError }}</p>
      <n-button type="primary" size="large" :loading="submitting" @click="handleSubmit">
        {{ submitting ? '提交中…' : '提交问卷' }}
      </n-button>
      <p class="submit-tip">请确认填写无误后提交</p>
    </div>
    <n-alert v-else type="info">预览模式：填写内容不会被保存。</n-alert>
  </div>
</template>

<style scoped>
.survey-form {
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.question-block {
  min-width: 0;
}

.question-title-row {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 6px 8px;
  color: #1f2430;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.65;
}

.question-index {
  font-weight: 700;
}

.question-title {
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.required-star {
  color: #d03050;
  font-weight: 700;
}

.question-description {
  margin: 6px 0 0;
  color: #7b8292;
  font-size: 13px;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.question-controls {
  margin-top: 12px;
}

.other-choice {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  width: 100%;
}

.other-choice .n-input {
  flex: 1;
  min-width: 180px;
  max-width: 440px;
}

.question-error {
  margin: 8px 0 0;
  color: #d03050;
  font-size: 13px;
  line-height: 1.5;
}

.submit-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  padding-top: 4px;
}

.submit-area .n-button {
  min-width: 180px;
}

.submit-tip {
  margin: 0;
  color: #9aa0ad;
  font-size: 12px;
}

.submit-error {
  margin: 0;
}
</style>
