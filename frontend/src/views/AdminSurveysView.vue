<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NDataTable,
  NDropdown,
  NEmpty,
  NIcon,
  NSpace,
  NSpin,
  NStatistic,
  NTag,
  useDialog,
  useMessage,
  type DataTableColumns,
  type DropdownOption,
} from 'naive-ui'
import { AddOutline, EllipsisHorizontalOutline, RefreshOutline } from '@vicons/ionicons5'
import { api, ApiError } from '@/api/client'
import type { SurveySummary } from '@/types'
import { copyText, formatDateTime } from '@/utils/format'
import {
  createDefaultSurveyPayload,
  surveyStatusInfo,
  summarizeStatusCounts,
} from '@/utils/survey'

const router = useRouter()
const dialog = useDialog()
const message = useMessage()

const surveys = ref<SurveySummary[]>([])
const loading = ref(true)
const creating = ref(false)
const errorMessage = ref('')

const stats = computed(() => summarizeStatusCounts(surveys.value))

function errorText(error: unknown, fallback: string): string {
  return error instanceof ApiError ? error.message : fallback
}

async function load(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    surveys.value = await api.listSurveys()
  } catch (error) {
    errorMessage.value = errorText(error, '加载问卷列表失败')
  } finally {
    loading.value = false
  }
}

async function createSurvey(): Promise<void> {
  if (creating.value) return
  creating.value = true
  try {
    const survey = await api.createSurvey(createDefaultSurveyPayload('未命名问卷'))
    await router.push({ name: 'survey-edit', params: { id: survey.id } })
  } catch (error) {
    message.error(errorText(error, '创建问卷失败'))
  } finally {
    creating.value = false
  }
}

function publicUrl(survey: SurveySummary): string {
  return `${window.location.origin}/vm/${survey.code}`
}

async function copyLink(survey: SurveySummary): Promise<void> {
  const ok = await copyText(publicUrl(survey))
  if (ok) message.success('填写链接已复制')
  else message.error('复制失败，请手动复制地址')
}

async function duplicateSurvey(survey: SurveySummary): Promise<void> {
  try {
    const copy = await api.duplicateSurvey(survey.id)
    message.success('已复制为新的草稿问卷')
    await router.push({ name: 'survey-edit', params: { id: copy.id } })
  } catch (error) {
    message.error(errorText(error, '复制问卷失败'))
  }
}

function confirmDelete(survey: SurveySummary): void {
  dialog.warning({
    title: '删除草稿',
    content: `确定删除「${survey.title}」吗？删除后无法恢复。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await api.deleteSurvey(survey.id)
        message.success('草稿已删除')
        await load()
      } catch (error) {
        message.error(errorText(error, '删除失败'))
      }
    },
  })
}

function moreOptions(survey: SurveySummary): DropdownOption[] {
  const options: DropdownOption[] = [
    { label: '查看结果', key: 'results' },
    { label: '复制问卷', key: 'duplicate' },
  ]
  if (survey.status !== 'draft') {
    options.push({ label: '复制填写链接', key: 'copy' })
  }
  if (survey.status === 'draft') {
    options.push({ type: 'divider', key: 'divider' })
    options.push({ label: '删除草稿', key: 'delete' })
  }
  return options
}

function handleMore(key: string | number, survey: SurveySummary): void {
  switch (key) {
    case 'results':
      void router.push({ name: 'survey-results', params: { id: survey.id } })
      break
    case 'duplicate':
      void duplicateSurvey(survey)
      break
    case 'copy':
      void copyLink(survey)
      break
    case 'delete':
      confirmDelete(survey)
      break
  }
}

const columns = computed<DataTableColumns<SurveySummary>>(() => [
  {
    title: '问卷',
    key: 'title',
    minWidth: 260,
    render: (row) =>
      h('div', { class: 'survey-title-cell' }, [
        h('div', { class: 'survey-title-text' }, row.title),
        h('div', { class: 'survey-code-text' }, `/vm/${row.code}`),
      ]),
  },
  {
    title: '状态',
    key: 'status',
    width: 108,
    render: (row) => {
      const info = surveyStatusInfo(row.status, row.acceptingResponses, row.settings)
      return h(NTag, { size: 'small', bordered: false, type: info.type }, { default: () => info.label })
    },
  },
  {
    title: '答卷数',
    key: 'responseCount',
    width: 96,
    render: (row) => h('span', { class: 'response-count' }, row.responseCount)
  },
  {
    title: '最近修改',
    key: 'updatedAt',
    width: 168,
    render: (row) => formatDateTime(row.updatedAt),
  },
  {
    title: '操作',
    key: 'actions',
    width: 150,
    fixed: 'right',
    render: (row) =>
      h(NSpace, { size: 4, wrap: false, align: 'center' }, {
        default: () => [
          h(
            NButton,
            {
              text: true,
              type: 'primary',
              size: 'small',
              onClick: () => void router.push({ name: 'survey-edit', params: { id: row.id } }),
            },
            { default: () => '编辑' },
          ),
          h(
            NDropdown,
            {
              trigger: 'click',
              options: moreOptions(row),
              onSelect: (key: string | number) => handleMore(key, row),
            },
            {
              default: () =>
                h(
                  NButton,
                  { quaternary: true, size: 'small', 'aria-label': '更多操作' },
                  {
                    icon: () =>
                      h(NIcon, null, { default: () => h(EllipsisHorizontalOutline) }),
                  },
                ),
            },
          ),
        ],
      }),
  },
])

onMounted(load)
</script>

<template>
  <div>
    <div class="page-header">
      <div class="page-heading">
        <h1 class="page-title">我的问卷</h1>
        <p class="page-subtitle">创建问卷、发布填写链接，并在这里查看收集进度。</p>
      </div>
      <div class="page-actions">
        <n-button quaternary :loading="loading" @click="load">
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          刷新
        </n-button>
        <n-button type="primary" :loading="creating" @click="createSurvey">
          <template #icon>
            <n-icon><add-outline /></n-icon>
          </template>
          新建问卷
        </n-button>
      </div>
    </div>

    <div class="stat-grid">
      <n-card size="small" class="stat-card">
        <n-statistic label="问卷总数" :value="stats.total" />
      </n-card>
      <n-card size="small" class="stat-card">
        <n-statistic label="正在收集" :value="stats.published" />
      </n-card>
      <n-card size="small" class="stat-card">
        <n-statistic label="累计答卷" :value="stats.responses" />
      </n-card>
    </div>

    <n-alert v-if="errorMessage" type="error" class="list-alert">
      {{ errorMessage }}
    </n-alert>

    <n-card class="list-card">
      <template #header>
        <div class="card-heading">
          <span>全部问卷</span>
          <span v-if="!loading && !errorMessage" class="card-count">{{ surveys.length }} 份</span>
        </div>
      </template>

      <n-spin :show="loading">
        <div v-if="!loading && !errorMessage && surveys.length === 0" class="empty-wrap">
          <n-empty description="还没有问卷，创建第一份问卷开始收集吧">
            <template #extra>
              <n-button type="primary" :loading="creating" @click="createSurvey">新建问卷</n-button>
            </template>
          </n-empty>
        </div>
        <n-data-table
          v-else-if="!errorMessage"
          :columns="columns"
          :data="surveys"
          :row-key="(row: SurveySummary) => row.id"
          :scroll-x="880"
          size="small"
        />
        <div v-else class="empty-wrap">
          <n-empty description="暂时无法加载问卷列表" />
        </div>
      </n-spin>
    </n-card>
  </div>
</template>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 18px;
}

.list-alert {
  margin-bottom: 16px;
}

.card-heading {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
}

.card-count {
  color: #9aa0ad;
  font-size: 12px;
  font-weight: 400;
}

.empty-wrap {
  padding: 36px 0 28px;
}

:deep(.survey-title-text) {
  color: #1f2430;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

:deep(.survey-code-text) {
  margin-top: 3px;
  color: #9aa0ad;
  font-size: 12px;
}

:deep(.response-count) {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 640px) {
  .stat-grid {
    grid-template-columns: 1fr;
    gap: 10px;
  }
}
</style>
