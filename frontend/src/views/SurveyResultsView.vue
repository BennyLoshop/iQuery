<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NEmpty,
  NIcon,
  NModal,
  NPagination,
  NProgress,
  NResult,
  NSpin,
  NStatistic,
  NTabPane,
  NTabs,
  NTag,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import {
  ArrowBackOutline,
  DownloadOutline,
  RefreshOutline,
} from '@vicons/ionicons5'
import { api, ApiError } from '@/api/client'
import type {
  AnswerValue,
  Question,
  QuestionSummary,
  SubmissionItem,
  SubmissionList,
  SurveyDetail,
  SurveySummaryResult,
} from '@/types'
import {
  formatDateTimeWithSeconds,
  formatDuration,
  formatPercent,
} from '@/utils/format'
import {
  answerDisplay,
  findSubmissionAnswer,
  questionTypeLabels,
  surveyStatusInfo,
} from '@/utils/survey'

const route = useRoute()
const router = useRouter()
const message = useMessage()

const surveyId = computed(() => String(route.params.id))
const survey = ref<SurveyDetail | null>(null)
const summary = ref<SurveySummaryResult | null>(null)
const loading = ref(true)
const loadError = ref('')
const activeTab = ref<'summary' | 'submissions'>('summary')
const page = ref(1)
const pageSize = 10
const TEXT_PREVIEW_LIMIT = 10
const submissions = ref<SubmissionList>({ items: [], total: 0, page: 1, pageSize })
const listLoading = ref(false)
const exporting = ref(false)
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref<SubmissionItem | null>(null)

const statusInfo = computed(() =>
  survey.value
    ? surveyStatusInfo(survey.value.status, survey.value.acceptingResponses, survey.value.settings)
    : { label: '', type: 'default' as const },
)

function errorText(error: unknown, fallback: string): string {
  return error instanceof ApiError ? error.message : fallback
}

function questionById(questionId: string): Question | undefined {
  return survey.value?.questions.find((question) => question.id === questionId)
}

function allowOtherOf(questionId: string): boolean {
  return questionById(questionId)?.allowOther ?? false
}

function ratingScaleOf(questionId: string): number {
  return questionById(questionId)?.ratingScale ?? 5
}

function averageText(value: number | null): string {
  if (value === null) return '—'
  return value.toFixed(2).replace(/\.?0+$/, '')
}

async function fetchSubmissions(pageNumber: number): Promise<void> {
  listLoading.value = true
  try {
    const result = await api.getSubmissions(surveyId.value, pageNumber, pageSize)
    submissions.value = result
    page.value = result.page
  } finally {
    listLoading.value = false
  }
}

async function loadAll(): Promise<void> {
  loading.value = true
  loadError.value = ''
  try {
    const [surveyData, summaryData] = await Promise.all([
      api.getSurvey(surveyId.value),
      api.getSummary(surveyId.value),
    ])
    survey.value = surveyData
    summary.value = summaryData
    await fetchSubmissions(1)
    document.title = `${surveyData.title} - 问卷结果 - 中育新问卷`
  } catch (error) {
    loadError.value = errorText(error, '加载问卷结果失败')
  } finally {
    loading.value = false
  }
}

function changePage(nextPage: number): void {
  void fetchSubmissions(nextPage).catch((error) => {
    message.error(errorText(error, '加载答卷失败'))
  })
}

async function exportCsv(): Promise<void> {
  if (!survey.value || exporting.value) return
  exporting.value = true
  try {
    await api.downloadCsv(survey.value.id, survey.value.title)
    message.success('CSV 已开始下载')
  } catch (error) {
    message.error(errorText(error, '导出失败，请稍后重试'))
  } finally {
    exporting.value = false
  }
}

async function openDetail(submissionId: string): Promise<void> {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await api.getSubmission(surveyId.value, submissionId)
  } catch (error) {
    message.error(errorText(error, '加载答卷详情失败'))
    detailVisible.value = false
  } finally {
    detailLoading.value = false
  }
}

function detailAnswer(question: Question): AnswerValue | undefined {
  if (!detail.value) return undefined
  return findSubmissionAnswer(detail.value.answers, question.id)
}

function detailAnswerText(question: Question): string {
  const text = answerDisplay(question, detailAnswer(question))
  return text || '未作答'
}

const submissionColumns = computed<DataTableColumns<SubmissionItem>>(() => {
  const columns: DataTableColumns<SubmissionItem> = [
    {
      title: '序号',
      key: 'index',
      width: 62,
      render: (_row, index) => (submissions.value.page - 1) * submissions.value.pageSize + index + 1,
    },
    {
      title: '提交时间',
      key: 'submittedAt',
      width: 168,
      render: (row) => formatDateTimeWithSeconds(row.submittedAt),
    },
    {
      title: '耗时',
      key: 'durationMs',
      width: 92,
      render: (row) => formatDuration(row.durationMs),
    },
  ]
  for (const [index, question] of (survey.value?.questions ?? []).entries()) {
    columns.push({
      title: `Q${index + 1} ${question.title}`,
      key: question.id,
      width: 220,
      render: (row) => {
        const text = answerDisplay(question, findSubmissionAnswer(row.answers, question.id))
        return h('div', { class: 'answer-cell', title: text || '未作答' }, text || '—')
      },
    })
  }
  columns.push({
    title: '操作',
    key: 'actions',
    width: 72,
    fixed: 'right',
    render: (row) =>
      h(
        NButton,
        { text: true, type: 'primary', size: 'small', onClick: () => void openDetail(row.id) },
        { default: () => '查看' },
      ),
  })
  return columns
})

function summaryAllowOther(item: QuestionSummary): boolean {
  return allowOtherOf(item.questionId)
}

onMounted(loadAll)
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
        <div class="result-title-row">
          <h1 class="page-title">问卷结果</h1>
          <n-tag v-if="survey" size="small" :type="statusInfo.type">
            {{ statusInfo.label }}
          </n-tag>
        </div>
        <p v-if="survey" class="page-subtitle">
          {{ survey.title }} · 已收集 {{ survey.responseCount }} 份答卷
        </p>
      </div>
      <div v-if="survey" class="page-actions">
        <n-button quaternary @click="router.push({ name: 'survey-edit', params: { id: survey.id } })">
          编辑问卷
        </n-button>
        <n-button quaternary :loading="loading" @click="loadAll">
          <template #icon><n-icon><refresh-outline /></n-icon></template>
          刷新
        </n-button>
        <n-button type="primary" :loading="exporting" @click="exportCsv">
          <template #icon><n-icon><download-outline /></n-icon></template>
          导出 CSV
        </n-button>
      </div>
    </div>

    <n-spin :show="loading">
      <n-result v-if="loadError" status="error" title="结果加载失败" :description="loadError">
        <template #footer>
          <n-button type="primary" @click="loadAll">重试</n-button>
        </template>
      </n-result>

      <n-card v-else-if="survey && summary" class="tabs-card">
        <n-tabs v-model:value="activeTab" type="line" animated>
          <n-tab-pane name="summary" tab="统计">
            <div v-if="summary.responseCount === 0" class="empty-panel">
              <n-empty description="还没有答卷，发布并分享问卷后会在这里显示统计" />
            </div>
            <div v-else class="summary-list">
              <n-card
                v-for="(item, index) in summary.questions"
                :key="item.questionId"
                class="summary-card"
                size="small"
              >
                <template #header>
                  <div class="summary-title">
                    <span class="summary-index">{{ index + 1 }}.</span>
                    <span>{{ item.title }}</span>
                    <n-tag size="small" type="info">
                      {{ questionTypeLabels[item.type] }}
                    </n-tag>
                  </div>
                </template>
                <template #header-extra>
                  <span class="answered-count">已答 {{ item.answeredCount }} 份</span>
                </template>

                <template v-if="item.type === 'single' || item.type === 'multiple' || item.type === 'select'">
                  <p v-if="item.type === 'multiple'" class="summary-note">
                    多选题百分比按作答人数计算，各项合计可能超过 100%。
                  </p>
                  <div class="bar-list">
                    <div v-for="option in item.options" :key="option.optionId" class="bar-row">
                      <div class="bar-head">
                        <span class="bar-label">{{ option.label }}</span>
                        <span class="bar-value">{{ option.count }} 人 · {{ formatPercent(option.percent) }}</span>
                      </div>
                      <n-progress
                        type="line"
                        :percentage="Math.min(100, option.percent)"
                        :show-indicator="false"
                      />
                    </div>
                    <div v-if="item.otherCount > 0 || summaryAllowOther(item)" class="bar-row">
                      <div class="bar-head">
                        <span class="bar-label">其它</span>
                        <span class="bar-value">{{ item.otherCount }} 人 · {{ formatPercent(item.otherPercent) }}</span>
                      </div>
                      <n-progress
                        type="line"
                        :percentage="Math.min(100, item.otherPercent)"
                        :show-indicator="false"
                      />
                    </div>
                  </div>
                  <div v-if="item.otherAnswers.length > 0" class="other-answers">
                    <div class="other-answers-title">“其它”填写内容</div>
                    <div class="other-answer-list">
                      <div v-for="other in item.otherAnswers" :key="other.text" class="other-answer-item">
                        <span class="other-answer-text">{{ other.text }}</span>
                        <n-tag size="small">{{ other.count }} 次</n-tag>
                      </div>
                    </div>
                  </div>
                </template>

                <template v-else-if="item.type === 'rating'">
                  <div class="rating-summary">
                    <n-statistic
                      :value="averageText(item.ratingAverage)"
                      :label="`平均分 / ${ratingScaleOf(item.questionId)} 分`"
                    />
                    <div class="bar-list rating-bars">
                      <div v-for="rating in item.ratingCounts" :key="rating.score" class="bar-row">
                        <div class="bar-head">
                          <span class="bar-label">{{ rating.score }} 星</span>
                          <span class="bar-value">{{ rating.count }} 人 · {{ formatPercent(rating.percent) }}</span>
                        </div>
                        <n-progress
                          type="line"
                          :percentage="Math.min(100, rating.percent)"
                          :show-indicator="false"
                        />
                      </div>
                    </div>
                  </div>
                </template>

                <template v-else>
                  <div v-if="item.textAnswers.length > 0" class="text-answer-list">
                    <div
                      v-for="(text, textIndex) in item.textAnswers.slice(0, TEXT_PREVIEW_LIMIT)"
                      :key="textIndex"
                      class="text-answer"
                    >
                      <span class="text-answer-index">{{ textIndex + 1 }}</span>
                      <span class="text-answer-content">{{ text }}</span>
                    </div>
                  </div>
                  <n-empty v-else size="small" description="暂无文字回答" />
                  <p v-if="item.textTotal > TEXT_PREVIEW_LIMIT" class="summary-note truncated-note">
                    仅预览最近 {{ TEXT_PREVIEW_LIMIT }} 条，共 {{ item.textTotal }} 条；完整内容请查看答卷明细或导出 CSV。
                  </p>
                </template>
              </n-card>
            </div>
          </n-tab-pane>

          <n-tab-pane name="submissions" tab="答卷明细">
            <div v-if="survey.responseCount === 0" class="empty-panel">
              <n-empty description="还没有答卷" />
            </div>
            <template v-else>
              <n-spin :show="listLoading">
                <n-data-table
                  :columns="submissionColumns"
                  :data="submissions.items"
                  :row-key="(row: SubmissionItem) => row.id"
                  :pagination="false"
                  :scroll-x="Math.max(760, 64 + 168 + 92 + (survey.questions.length) * 220 + 72)"
                  size="small"
                />
              </n-spin>
              <div class="pagination-wrap">
                <span class="pagination-total">共 {{ submissions.total }} 份答卷</span>
                <n-pagination
                  :page="page"
                  :page-size="pageSize"
                  :item-count="submissions.total"
                  :page-slot="5"
                  @update:page="changePage"
                />
              </div>
            </template>
          </n-tab-pane>
        </n-tabs>
      </n-card>
    </n-spin>

    <n-modal
      v-model:show="detailVisible"
      preset="card"
      title="答卷详情"
      :style="{ width: 'min(720px, calc(100vw - 24px))' }"
      :mask-closable="true"
    >
      <n-spin :show="detailLoading">
        <div v-if="detail && survey" class="detail-body">
          <div class="detail-meta">
            <span>提交时间：{{ formatDateTimeWithSeconds(detail.submittedAt) }}</span>
            <span>填写耗时：{{ formatDuration(detail.durationMs) }}</span>
          </div>
          <div class="detail-id">答卷编号：{{ detail.id }}</div>
          <div v-for="(question, index) in survey.questions" :key="question.id" class="detail-question">
            <div class="detail-question-title">{{ index + 1 }}. {{ question.title }}</div>
            <div
              class="detail-answer"
              :class="{ 'detail-answer-empty': !answerDisplay(question, detailAnswer(question)) }"
            >
              {{ detailAnswerText(question) }}
            </div>
          </div>
        </div>
        <div v-else-if="!detailLoading" class="detail-empty">
          <n-empty description="暂无答卷详情" />
        </div>
      </n-spin>
    </n-modal>
  </div>
</template>

<style scoped>
.back-button {
  margin: 0 0 6px -10px;
}

.result-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.empty-panel {
  padding: 36px 0 26px;
}

.summary-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 4px;
}

.summary-title {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 6px 8px;
  color: #1f2430;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.6;
}

.answered-count {
  color: #9aa0ad;
  font-size: 12px;
  white-space: nowrap;
}

.summary-note {
  margin: 0 0 12px;
  color: #9aa0ad;
  font-size: 12px;
  line-height: 1.6;
}

.truncated-note {
  margin: 12px 0 0;
}

.bar-list {
  display: flex;
  flex-direction: column;
  gap: 13px;
}

.bar-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 5px;
  font-size: 13px;
  line-height: 1.5;
}

.bar-label {
  color: #3f4655;
  overflow-wrap: anywhere;
}

.bar-value {
  flex: 0 0 auto;
  color: #7b8292;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.other-answers {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid #efeff5;
}

.other-answers-title {
  margin-bottom: 8px;
  color: #7b8292;
  font-size: 12px;
  font-weight: 500;
}

.other-answer-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.other-answer-item {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  font-size: 13px;
  line-height: 1.6;
}

.other-answer-text {
  color: #3f4655;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.rating-summary {
  display: grid;
  grid-template-columns: 170px minmax(0, 1fr);
  gap: 24px;
  align-items: start;
}

.text-answer-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 420px;
  overflow-y: auto;
}

.text-answer {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 0;
  border-bottom: 1px solid #efeff5;
  font-size: 13px;
  line-height: 1.7;
}

.text-answer:last-child {
  border-bottom: none;
}

.text-answer-index {
  flex: 0 0 auto;
  min-width: 20px;
  color: #9aa0ad;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.text-answer-content {
  color: #3f4655;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.pagination-wrap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding-top: 18px;
}

.pagination-total {
  color: #9aa0ad;
  font-size: 12px;
}

:deep(.answer-cell) {
  display: -webkit-box;
  overflow: hidden;
  color: #3f4655;
  line-height: 1.6;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.detail-body {
  max-height: 68vh;
  overflow-y: auto;
  padding-right: 4px;
}

.detail-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 22px;
  color: #5f6674;
  font-size: 13px;
  line-height: 1.6;
}

.detail-id {
  margin-top: 4px;
  color: #9aa0ad;
  font-size: 12px;
  word-break: break-all;
}

.detail-question {
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid #eef0f4;
}

.detail-question-title {
  margin-bottom: 8px;
  color: #1f2430;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.detail-answer {
  color: #3f4655;
  font-size: 14px;
  line-height: 1.75;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.detail-answer-empty {
  color: #b0b5c0;
}

.detail-empty {
  padding: 26px 0;
}

@media (max-width: 640px) {
  .rating-summary {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .page-actions {
    width: 100%;
  }
}
</style>
