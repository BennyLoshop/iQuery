<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NDatePicker,
  NDropdown,
  NIcon,
  NInput,
  NInputNumber,
  NModal,
  NResult,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  useDialog,
  useMessage,
  type DropdownOption,
} from 'naive-ui'
import {
  AddOutline,
  ArrowBackOutline,
  ArrowDownOutline,
  ArrowUpOutline,
  CloseOutline,
  CopyOutline,
  DocumentTextOutline,
  LinkOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import { api, ApiError } from '@/api/client'
import SurveyForm from '@/components/SurveyForm.vue'
import type {
  PublicSurvey,
  Question,
  QuestionType,
  SurveyDetail,
  SurveyFormValues,
  SurveyPayload,
} from '@/types'
import { copyText } from '@/utils/format'
import {
  createNewQuestion,
  defaultThankYouText,
  makeId,
  questionTypeLabels,
  questionTypeOptions,
  surveyStatusInfo,
} from '@/utils/survey'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const surveyId = computed(() => String(route.params.id))
const loading = ref(true)
const loadError = ref('')
const survey = ref<SurveyDetail | null>(null)
const saving = ref(false)
const acting = ref(false)
const dirty = ref(false)
const showPreview = ref(false)
const previewSurvey = ref<PublicSurvey | null>(null)

const form = reactive<SurveyFormValues>({
  title: '',
  description: '',
  thankYouText: defaultThankYouText,
  startAtMs: null,
  endAtMs: null,
})
const questions = ref<Question[]>([])

let settingForm = false
watch(
  [form, questions],
  () => {
    if (!settingForm) dirty.value = true
  },
  { deep: true },
)

const locked = computed(() => (survey.value?.responseCount ?? 0) > 0)
const statusInfo = computed(() =>
  survey.value
    ? surveyStatusInfo(survey.value.status, survey.value.acceptingResponses, survey.value.settings)
    : { label: '', type: 'default' as const },
)

const addQuestionOptions: DropdownOption[] = questionTypeOptions.map((option) => ({
  label: option.label,
  key: option.value,
}))
const ratingScaleOptions = Array.from({ length: 8 }, (_, index) => {
  const scale = index + 3
  return { label: `${scale} 星`, value: scale }
})

function errorText(error: unknown, fallback: string): string {
  return error instanceof ApiError ? error.message : fallback
}

function deepClone<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T
}

function parseTimeMs(value: string | null): number | null {
  if (!value) return null
  const parsed = Date.parse(value)
  return Number.isFinite(parsed) ? parsed : null
}

function applySurvey(data: SurveyDetail): void {
  settingForm = true
  survey.value = data
  form.title = data.title
  form.description = data.description
  form.thankYouText = data.settings.thankYouText
  form.startAtMs = parseTimeMs(data.settings.startAt)
  form.endAtMs = parseTimeMs(data.settings.endAt)
  questions.value = deepClone(data.questions).sort((a, b) => a.position - b.position)
  document.title = `${data.title} - 中育新问卷`
  void nextTick(() => {
    settingForm = false
    dirty.value = false
  })
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = ''
  try {
    applySurvey(await api.getSurvey(surveyId.value))
  } catch (error) {
    loadError.value = errorText(error, '加载问卷失败')
  } finally {
    loading.value = false
  }
}

function buildPayload(): SurveyPayload {
  return {
    title: form.title.trim(),
    description: form.description.trim(),
    settings: {
      thankYouText: form.thankYouText.trim(),
      startAt: form.startAtMs !== null ? new Date(form.startAtMs).toISOString() : null,
      endAt: form.endAtMs !== null ? new Date(form.endAtMs).toISOString() : null,
    },
    questions: questions.value.map((question, index) => ({ ...deepClone(question), position: index })),
  }
}

function validateForm(): string | null {
  if (!form.title.trim()) return '请填写问卷标题'
  if (
    form.startAtMs !== null &&
    form.endAtMs !== null &&
    form.startAtMs >= form.endAtMs
  ) {
    return '开始时间必须早于截止时间'
  }
  for (let index = 0; index < questions.value.length; index += 1) {
    const question = questions.value[index]
    const prefix = `第 ${index + 1} 题：`
    if (!question.title.trim()) return prefix + '请填写题目'
    if (question.type === 'single' || question.type === 'multiple' || question.type === 'select') {
      if (question.options.length < 2) return prefix + '选择题至少需要 2 个选项'
      if (question.options.some((option) => !option.label.trim())) {
        return prefix + '选项内容不能为空'
      }
    }
    if (question.type === 'single' || question.type === 'multiple') {
      if (question.allowOther && (question.otherMaxLength < 1 || question.otherMaxLength > 1000)) {
        return prefix + '“其它”内容的最大字数必须在 1 到 1000 之间'
      }
      if (question.type === 'multiple') {
        const capacity = multiCapacity(question)
        const minimum = question.validation.minSelected ?? 0
        const maximum = question.validation.maxSelected
        if (minimum > capacity) return prefix + '最少选择数量超出可选范围'
        if (maximum !== null && (maximum < 1 || maximum > capacity)) {
          return prefix + '最多选择数量超出可选范围'
        }
        if (maximum !== null && minimum > maximum) return prefix + '最少选择数量不能大于最多选择数量'
      }
    }
    if (question.type === 'text' || question.type === 'textarea') {
      const maximum = question.validation.maxLength ?? (question.type === 'text' ? 200 : 2000)
      const minimum = question.validation.minLength ?? 0
      if (maximum < 1 || maximum > 5000) return prefix + '文本最大长度必须在 1 到 5000 之间'
      if (minimum < 0 || minimum > maximum) return prefix + '文本最小长度不能大于最大长度'
    }
  }
  return null
}

async function save(silent = false): Promise<boolean> {
  if (!survey.value || saving.value) return false
  const issue = validateForm()
  if (issue) {
    message.warning(issue)
    return false
  }
  saving.value = true
  try {
    const updated = await api.updateSurvey(survey.value.id, buildPayload())
    applySurvey(updated)
    if (!silent) message.success('已保存')
    return true
  } catch (error) {
    message.error(errorText(error, '保存失败，请稍后重试'))
    return false
  } finally {
    saving.value = false
  }
}

function publicUrl(): string {
  return survey.value ? `${window.location.origin}/vm/${survey.value.code}` : ''
}

async function copyLink(): Promise<void> {
  if (!survey.value) return
  const ok = await copyText(publicUrl())
  if (ok) message.success('填写链接已复制')
  else message.error('复制失败，请手动复制地址')
}

function publish(): void {
  if (!survey.value || acting.value) return
  if (questions.value.length === 0) {
    message.warning('至少添加一道题目后才能发布')
    return
  }
  void (async () => {
    if (!(await save())) return
    dialog.info({
      title: '发布问卷',
      content: '发布后，填写者即可通过链接填写。尚无答卷时仍可调整题目；产生首份答卷后题目结构将锁定。确定发布吗？',
      positiveText: '确认发布',
      negativeText: '取消',
      onPositiveClick: async () => {
        if (!survey.value) return
        acting.value = true
        try {
          applySurvey(await api.publishSurvey(survey.value.id))
          message.success('问卷已发布')
        } catch (error) {
          message.error(errorText(error, '发布失败'))
        } finally {
          acting.value = false
        }
      },
    })
  })()
}

function closeSurvey(): void {
  if (!survey.value || acting.value) return
  dialog.warning({
    title: '关闭问卷',
    content: '关闭后填写者将无法提交，已收集的答卷会保留。之后可以重新开放。',
    positiveText: '确认关闭',
    negativeText: '取消',
    onPositiveClick: async () => {
      if (!survey.value) return
      acting.value = true
      try {
        applySurvey(await api.closeSurvey(survey.value.id))
        message.success('问卷已关闭')
      } catch (error) {
        message.error(errorText(error, '关闭失败'))
      } finally {
        acting.value = false
      }
    },
  })
}

async function reopenSurvey(): Promise<void> {
  if (!survey.value || acting.value) return
  acting.value = true
  try {
    applySurvey(await api.reopenSurvey(survey.value.id))
    message.success('问卷已重新开放')
  } catch (error) {
    message.error(errorText(error, '重新开放失败'))
  } finally {
    acting.value = false
  }
}

function openPreview(): void {
  if (!survey.value) return
  previewSurvey.value = {
    code: survey.value.code,
    title: form.title.trim() || '未命名问卷',
    description: form.description.trim(),
    thankYouText: form.thankYouText.trim() || defaultThankYouText,
    questions: deepClone(questions.value),
  }
  showPreview.value = true
}

function scrollToQuestion(id: string): void {
  void nextTick(() => {
    document.getElementById(`editor-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  })
}

function addQuestion(type: QuestionType): void {
  if (locked.value) return
  const question = createNewQuestion(type, questions.value.length)
  questions.value.push(question)
  scrollToQuestion(question.id)
}

function confirmRemoveQuestion(index: number): void {
  if (locked.value) return
  const question = questions.value[index]
  if (!question) return
  dialog.warning({
    title: '删除题目',
    content: `确定删除第 ${index + 1} 题「${question.title || '未命名题目'}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: () => {
      questions.value.splice(index, 1)
    },
  })
}

function duplicateQuestion(index: number): void {
  if (locked.value) return
  const original = questions.value[index]
  if (!original) return
  const copy = deepClone(original)
  copy.id = makeId('q')
  copy.options = copy.options.map((option) => ({ ...option, id: makeId('o') }))
  questions.value.splice(index + 1, 0, copy)
}

function moveQuestion(index: number, delta: number): void {
  if (locked.value) return
  const target = index + delta
  if (target < 0 || target >= questions.value.length) return
  const list = [...questions.value]
  const [item] = list.splice(index, 1)
  list.splice(target, 0, item)
  questions.value = list
}

function isChoice(question: Question): boolean {
  return question.type === 'single' || question.type === 'multiple' || question.type === 'select'
}

function multiCapacity(question: Question): number {
  return question.options.length + (question.allowOther ? 1 : 0)
}

function clampMultiValidation(question: Question): void {
  if (question.type !== 'multiple') return
  const capacity = multiCapacity(question)
  if (question.validation.minSelected !== null) {
    question.validation.minSelected = Math.max(0, Math.min(question.validation.minSelected, capacity))
  }
  if (question.validation.maxSelected !== null) {
    question.validation.maxSelected = Math.max(1, Math.min(question.validation.maxSelected, capacity))
  }
  if (
    question.validation.minSelected !== null &&
    question.validation.maxSelected !== null &&
    question.validation.minSelected > question.validation.maxSelected
  ) {
    question.validation.minSelected = question.validation.maxSelected
  }
}

function changeQuestionType(question: Question, type: QuestionType): void {
  if (locked.value || question.type === type) return
  const previous = question.type
  question.type = type
  if (type === 'single' || type === 'multiple' || type === 'select') {
    question.ratingScale = 0
    question.validation.minLength = null
    question.validation.maxLength = null
    if (previous === 'text' || previous === 'textarea' || previous === 'rating') {
      question.options = [
        { id: makeId('o'), label: '选项 1' },
        { id: makeId('o'), label: '选项 2' },
      ]
    }
    if (question.options.length < 2) {
      question.options = [
        { id: makeId('o'), label: '选项 1' },
        { id: makeId('o'), label: '选项 2' },
      ]
    }
    if (type === 'select') {
      question.allowOther = false
      question.otherMaxLength = 0
      question.validation.minSelected = null
      question.validation.maxSelected = null
    } else if (type === 'single') {
      question.validation.minSelected = null
      question.validation.maxSelected = null
    } else {
      if (question.allowOther && question.otherMaxLength < 1) question.otherMaxLength = 200
      clampMultiValidation(question)
    }
  } else if (type === 'text' || type === 'textarea') {
    question.options = []
    question.allowOther = false
    question.otherMaxLength = 0
    question.ratingScale = 0
    question.validation.minSelected = null
    question.validation.maxSelected = null
    if (previous !== 'text' && previous !== 'textarea') {
      question.validation.minLength = null
      question.validation.maxLength = type === 'text' ? 200 : 2000
    }
  } else {
    question.options = []
    question.allowOther = false
    question.otherMaxLength = 0
    question.ratingScale = 3 <= question.ratingScale && question.ratingScale <= 10 ? question.ratingScale : 5
    question.validation = { minSelected: null, maxSelected: null, minLength: null, maxLength: null }
  }
}

function setAllowOther(question: Question, value: boolean): void {
  if (locked.value) return
  question.allowOther = value
  question.otherMaxLength = value ? (question.otherMaxLength >= 1 ? question.otherMaxLength : 200) : 0
  clampMultiValidation(question)
}

function addOption(question: Question): void {
  if (locked.value || question.options.length >= 100) return
  question.options.push({ id: makeId('o'), label: `选项 ${question.options.length + 1}` })
  clampMultiValidation(question)
}

function removeOption(question: Question, index: number): void {
  if (locked.value || question.options.length <= 2) return
  question.options.splice(index, 1)
  clampMultiValidation(question)
}

function beforeUnload(event: BeforeUnloadEvent): void {
  if (dirty.value) {
    event.preventDefault()
    event.returnValue = ''
  }
}

onBeforeRouteLeave(() => {
  if (!dirty.value) return true
  return window.confirm('当前有未保存的修改，确定离开吗？')
})

onMounted(() => {
  window.addEventListener('beforeunload', beforeUnload)
  void load()
})
onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', beforeUnload)
})
</script>

<template>
  <div>
    <div class="page-header">
      <div class="page-heading">
        <n-button quaternary size="small" class="back-button" @click="router.push('/admin')">
          <template #icon>
            <n-icon><arrow-back-outline /></n-icon>
          </template>
          返回问卷列表
        </n-button>
        <div class="edit-title-row">
          <h1 class="page-title">编辑问卷</h1>
          <n-tag v-if="survey" size="small" :type="statusInfo.type">
            {{ statusInfo.label }}
          </n-tag>
          <n-tag v-if="dirty" size="small" type="warning">有未保存的修改</n-tag>
        </div>
        <p v-if="survey" class="page-subtitle">
          填写地址：{{ publicUrl() }} · 已收集 {{ survey.responseCount }} 份答卷
        </p>
      </div>
      <div v-if="survey" class="page-actions">
        <n-button quaternary :disabled="showPreview" @click="openPreview">预览</n-button>
        <n-button v-if="survey.status !== 'draft'" quaternary @click="copyLink">
          <template #icon>
            <n-icon><link-outline /></n-icon>
          </template>
          复制链接
        </n-button>
        <n-button quaternary @click="router.push({ name: 'survey-results', params: { id: survey.id } })">
          <template #icon>
            <n-icon><document-text-outline /></n-icon>
          </template>
          查看结果
        </n-button>
        <n-button :loading="saving" :disabled="acting" @click="save()">保存</n-button>
        <n-button
          v-if="survey.status === 'draft'"
          type="primary"
          :loading="saving || acting"
          @click="publish"
        >
          发布问卷
        </n-button>
        <n-button
          v-else-if="survey.status === 'published'"
          type="warning"
          :loading="acting"
          @click="closeSurvey"
        >
          关闭问卷
        </n-button>
        <n-button v-else type="primary" :loading="acting" @click="reopenSurvey">重新开放</n-button>
      </div>
    </div>

    <n-spin :show="loading">
      <n-result
        v-if="loadError"
        status="error"
        title="问卷加载失败"
        :description="loadError"
      >
        <template #footer>
          <n-space justify="center">
            <n-button @click="router.push('/admin')">返回列表</n-button>
            <n-button type="primary" @click="load">重试</n-button>
          </n-space>
        </template>
      </n-result>

      <div v-else-if="survey" class="edit-body">
        <n-alert v-if="locked" type="warning" class="edit-alert">
          该问卷已有 {{ survey.responseCount }} 份答卷，题目结构、选项与“其它”设置已锁定。仍可修改标题、说明、提交提示和时间设置；如需改题，请先复制问卷。
        </n-alert>
        <n-alert
          v-else-if="survey.status === 'published'"
          type="info"
          class="edit-alert"
        >
          问卷已发布且尚无答卷，题目仍可修改；产生首份答卷后题目结构将锁定。
        </n-alert>

        <n-card class="section-card">
          <template #header>
            <span class="section-title">问卷设置</span>
          </template>
          <div class="settings-grid">
            <div class="field field-full">
              <label class="field-label">问卷标题</label>
              <n-input
                v-model:value="form.title"
                placeholder="请输入问卷标题"
                :maxlength="200"
                show-count
              />
            </div>
            <div class="field field-full">
              <label class="field-label">问卷说明</label>
              <n-input
                v-model:value="form.description"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 5 }"
                placeholder="可填写问卷目的、填写要求等（选填）"
                :maxlength="5000"
              />
            </div>
            <div class="field">
              <label class="field-label">开始时间</label>
              <n-date-picker
                v-model:value="form.startAtMs"
                type="datetime"
                format="yyyy-MM-dd HH:mm"
                clearable
                placeholder="不限制"
                style="width: 100%"
              />
            </div>
            <div class="field">
              <label class="field-label">截止时间</label>
              <n-date-picker
                v-model:value="form.endAtMs"
                type="datetime"
                format="yyyy-MM-dd HH:mm"
                clearable
                placeholder="不限制"
                style="width: 100%"
              />
            </div>
            <div class="field field-full">
              <label class="field-label">提交后的提示文字</label>
              <n-input
                v-model:value="form.thankYouText"
                placeholder="感谢您的参与！"
                :maxlength="1000"
              />
            </div>
          </div>
        </n-card>

        <div class="questions-heading">
          <div>
            <h2 class="section-title">题目</h2>
            <p class="section-subtitle">共 {{ questions.length }} 题。单选题和多选题可以单独启用“其它”填写。</p>
          </div>
        </div>

        <n-empty
          v-if="questions.length === 0"
          description="还没有题目，从下方添加第一道题"
          class="empty-questions"
        />

        <div class="question-list">
          <n-card
            v-for="(question, index) in questions"
            :id="`editor-${question.id}`"
            :key="question.id"
            class="question-card"
            size="small"
          >
            <template #header>
              <div class="question-card-title">
                <n-tag size="small" type="primary">{{ index + 1 }}</n-tag>
                <n-tag size="small" type="info">{{ questionTypeLabels[question.type] }}</n-tag>
                <n-tag v-if="question.required" size="small">必答</n-tag>
                <n-tag v-if="question.allowOther" size="small">含“其它”</n-tag>
              </div>
            </template>
            <template #header-extra>
              <n-space :size="2" :wrap="false">
                <n-button
                  quaternary
                  size="small"
                  aria-label="上移题目"
                  :disabled="locked || index === 0"
                  @click="moveQuestion(index, -1)"
                >
                  <template #icon><n-icon><arrow-up-outline /></n-icon></template>
                </n-button>
                <n-button
                  quaternary
                  size="small"
                  aria-label="下移题目"
                  :disabled="locked || index === questions.length - 1"
                  @click="moveQuestion(index, 1)"
                >
                  <template #icon><n-icon><arrow-down-outline /></n-icon></template>
                </n-button>
                <n-button
                  quaternary
                  size="small"
                  aria-label="复制题目"
                  :disabled="locked"
                  @click="duplicateQuestion(index)"
                >
                  <template #icon><n-icon><copy-outline /></n-icon></template>
                </n-button>
                <n-button
                  quaternary
                  size="small"
                  aria-label="删除题目"
                  :disabled="locked"
                  @click="confirmRemoveQuestion(index)"
                >
                  <template #icon><n-icon><trash-outline /></n-icon></template>
                </n-button>
              </n-space>
            </template>

            <div class="question-editor">
              <div class="field field-full">
                <label class="field-label">题目</label>
                <n-input
                  v-model:value="question.title"
                  :disabled="locked"
                  placeholder="请输入题目"
                  :maxlength="500"
                />
              </div>
              <div class="field field-full">
                <label class="field-label">补充说明（选填）</label>
                <n-input
                  v-model:value="question.description"
                  type="textarea"
                  :disabled="locked"
                  :autosize="{ minRows: 1, maxRows: 3 }"
                  placeholder="可补充填写提示"
                  :maxlength="2000"
                />
              </div>
              <div class="field-row">
                <div class="field">
                  <label class="field-label">题型</label>
                  <n-select
                    :value="question.type"
                    :options="questionTypeOptions"
                    :disabled="locked"
                    @update:value="(value) => changeQuestionType(question, value as QuestionType)"
                  />
                </div>
                <div class="field field-required-switch">
                  <label class="field-label">是否必答</label>
                  <div class="switch-line">
                    <n-switch v-model:value="question.required" :disabled="locked" />
                    <span class="switch-text">{{ question.required ? '必答' : '选填' }}</span>
                  </div>
                </div>
              </div>

              <template v-if="isChoice(question)">
                <div class="field field-full">
                  <label class="field-label">选项</label>
                  <n-space vertical :size="8" class="option-list">
                    <div
                      v-for="(option, optionIndex) in question.options"
                      :key="option.id"
                      class="option-row"
                    >
                      <span class="option-index">{{ String.fromCharCode(65 + (optionIndex % 26)) }}</span>
                      <n-input
                        v-model:value="option.label"
                        :disabled="locked"
                        :maxlength="500"
                        :placeholder="`选项 ${optionIndex + 1}`"
                      />
                      <n-button
                        quaternary
                        size="small"
                        aria-label="删除选项"
                        :disabled="locked || question.options.length <= 2"
                        @click="removeOption(question, optionIndex)"
                      >
                        <template #icon><n-icon><close-outline /></n-icon></template>
                      </n-button>
                    </div>
                    <n-button
                      dashed
                      size="small"
                      :disabled="locked || question.options.length >= 100"
                      @click="addOption(question)"
                    >
                      + 添加选项
                    </n-button>
                  </n-space>
                </div>

                <template v-if="question.type === 'single' || question.type === 'multiple'">
                  <div class="other-config">
                    <div class="field other-switch-field">
                      <label class="field-label">允许“其它”</label>
                      <div class="switch-line">
                        <n-switch
                          :value="question.allowOther"
                          :disabled="locked"
                          @update:value="(value) => setAllowOther(question, value)"
                        />
                        <span class="switch-text">{{ question.allowOther ? '已启用' : '未启用' }}</span>
                      </div>
                    </div>
                    <div v-if="question.allowOther" class="field other-length-field">
                      <label class="field-label">“其它”最多字数</label>
                      <n-input-number
                        v-model:value="question.otherMaxLength"
                        :min="1"
                        :max="1000"
                        :precision="0"
                        :disabled="locked"
                        style="width: 160px"
                      />
                    </div>
                  </div>
                  <p class="field-hint">
                    启用后，选项末尾会出现“其它”输入框；选中“其它”必须填写内容，并计入选择数量限制。
                  </p>
                </template>

                <template v-if="question.type === 'multiple'">
                  <div class="field-row">
                    <div class="field">
                      <label class="field-label">最少选择</label>
                      <n-input-number
                        v-model:value="question.validation.minSelected"
                        :min="0"
                        :max="multiCapacity(question)"
                        :precision="0"
                        :disabled="locked"
                        clearable
                        placeholder="选填，必答至少选 1 项"
                        style="width: 100%"
                      />
                    </div>
                    <div class="field">
                      <label class="field-label">最多选择</label>
                      <n-input-number
                        v-model:value="question.validation.maxSelected"
                        :min="1"
                        :max="multiCapacity(question)"
                        :precision="0"
                        :disabled="locked"
                        clearable
                        placeholder="不限制"
                        style="width: 100%"
                      />
                    </div>
                  </div>
                </template>
              </template>

              <template v-else-if="question.type === 'text' || question.type === 'textarea'">
                <div class="field-row">
                  <div class="field">
                    <label class="field-label">最少字数</label>
                    <n-input-number
                      v-model:value="question.validation.minLength"
                      :min="0"
                      :max="5000"
                      :precision="0"
                      :disabled="locked"
                      clearable
                      placeholder="不限"
                      style="width: 100%"
                    />
                  </div>
                  <div class="field">
                    <label class="field-label">最多字数</label>
                    <n-input-number
                      v-model:value="question.validation.maxLength"
                      :min="1"
                      :max="5000"
                      :precision="0"
                      :disabled="locked"
                      clearable
                      :placeholder="question.type === 'text' ? '默认 200' : '默认 2000'"
                      style="width: 100%"
                    />
                  </div>
                </div>
              </template>

              <template v-else-if="question.type === 'rating'">
                <div class="field rating-scale-field">
                  <label class="field-label">评分星数</label>
                  <n-select
                    v-model:value="question.ratingScale"
                    :options="ratingScaleOptions"
                    :disabled="locked"
                    style="max-width: 180px"
                  />
                </div>
              </template>
            </div>
          </n-card>
        </div>

        <div v-if="!locked" class="add-question-area">
          <n-dropdown
            trigger="click"
            :options="addQuestionOptions"
            @select="(key) => addQuestion(key as QuestionType)"
          >
            <n-button dashed block>
              <template #icon><n-icon><add-outline /></n-icon></template>
              添加题目 ▾
            </n-button>
          </n-dropdown>
        </div>
      </div>
    </n-spin>

    <n-modal
      v-model:show="showPreview"
      preset="card"
      title="问卷预览"
      class="preview-modal"
      :style="{ width: 'min(760px, calc(100vw - 24px))' }"
      :mask-closable="true"
    >
      <div v-if="previewSurvey" class="preview-content">
        <h2 class="preview-title">{{ previewSurvey.title }}</h2>
        <p v-if="previewSurvey.description" class="preview-description">{{ previewSurvey.description }}</p>
        <survey-form :survey="previewSurvey" preview />
      </div>
    </n-modal>
  </div>
</template>

<style scoped>
.back-button {
  margin: 0 0 6px -10px;
}

.edit-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.edit-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.section-title {
  margin: 0;
  color: #1f2430;
  font-size: 16px;
  font-weight: 600;
}

.section-subtitle {
  margin: 5px 0 0;
  color: #7b8292;
  font-size: 13px;
  line-height: 1.6;
}

.settings-grid,
.question-editor {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.field {
  min-width: 0;
}

.field-full {
  grid-column: 1 / -1;
}

.field-label {
  display: block;
  margin-bottom: 7px;
  color: #4b5261;
  font-size: 13px;
  font-weight: 500;
  line-height: 1.5;
}

.field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  grid-column: 1 / -1;
}

.field-required-switch {
  max-width: 220px;
}

.switch-line {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 34px;
}

.switch-text {
  color: #7b8292;
  font-size: 13px;
}

.questions-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  margin-top: 6px;
}

.question-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.question-card {
  scroll-margin-top: 86px;
}

.question-card-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.option-list {
  width: 100%;
}

.option-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.option-index {
  flex: 0 0 auto;
  color: #7b8292;
  font-size: 12px;
}

.other-config {
  display: flex;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 16px 28px;
  grid-column: 1 / -1;
}

.other-length-field {
  flex: 0 0 auto;
}

.field-hint {
  grid-column: 1 / -1;
  margin: 0;
  color: #9aa0ad;
  font-size: 12px;
  line-height: 1.6;
}

.rating-scale-field {
  grid-column: 1 / -1;
}

.add-question-area {
  margin-top: 2px;
}

.empty-questions {
  padding: 26px 0;
}

.preview-content {
  max-height: 68vh;
  overflow-y: auto;
  padding-right: 6px;
}

.preview-title {
  margin: 0;
  color: #1f2430;
  font-size: 22px;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.preview-description {
  margin: 10px 0 22px;
  color: #5f6674;
  font-size: 14px;
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

@media (max-width: 720px) {
  .settings-grid,
  .question-editor,
  .field-row {
    grid-template-columns: 1fr;
  }

  .field-required-switch {
    max-width: none;
  }

  .page-actions {
    width: 100%;
  }
}
</style>
