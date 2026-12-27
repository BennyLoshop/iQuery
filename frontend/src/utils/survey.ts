import type {
  AnswerValue,
  Question,
  QuestionType,
  SurveyDetail,
  SurveyPayload,
  SurveySettings,
  SurveyStatus,
  SurveySummary,
} from '@/types'

export const questionTypeLabels: Record<QuestionType, string> = {
  single: '单选',
  multiple: '多选',
  select: '下拉选择',
  text: '单行填空',
  textarea: '多行填空',
  rating: '评分',
}

export const questionTypeOptions: Array<{ label: string; value: QuestionType }> = [
  { label: '单选', value: 'single' },
  { label: '多选', value: 'multiple' },
  { label: '下拉选择', value: 'select' },
  { label: '单行填空', value: 'text' },
  { label: '多行填空', value: 'textarea' },
  { label: '评分', value: 'rating' },
]

export const defaultThankYouText = '感谢您的参与！'

export function makeId(prefix: 'q' | 'o'): string {
  const bytes = new Uint8Array(8)
  if (window.crypto?.getRandomValues) {
    window.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i += 1) bytes[i] = Math.floor(Math.random() * 256)
  }
  return `${prefix}_${Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')}`
}

export function createEmptySettings(): SurveySettings {
  return {
    thankYouText: defaultThankYouText,
    startAt: null,
    endAt: null,
  }
}

export function createDefaultSurveyPayload(title = '未命名问卷'): SurveyPayload {
  return {
    title,
    description: '',
    settings: createEmptySettings(),
    questions: [],
  }
}

export function createNewQuestion(type: QuestionType, position: number): Question {
  const choose = type === 'single' || type === 'multiple' || type === 'select'
  const question: Question = {
    id: makeId('q'),
    type,
    title: '未命名题目',
    description: '',
    required: type !== 'text' && type !== 'textarea',
    position,
    options: choose
      ? [
          { id: makeId('o'), label: '选项 1' },
          { id: makeId('o'), label: '选项 2' },
        ]
      : [],
    allowOther: false,
    otherMaxLength: 0,
    ratingScale: type === 'rating' ? 5 : 0,
    validation: {
      minSelected: null,
      maxSelected: null,
      minLength: null,
      maxLength: type === 'text' ? 200 : type === 'textarea' ? 2000 : null,
    },
  }
  return question
}

export function toSurveyPayload(survey: SurveyDetail): SurveyPayload {
  return {
    title: survey.title,
    description: survey.description,
    settings: {
      thankYouText: survey.settings.thankYouText,
      startAt: survey.settings.startAt,
      endAt: survey.settings.endAt,
    },
    questions: JSON.parse(JSON.stringify(survey.questions)) as Question[],
  }
}

export function surveyStatusInfo(
  status: SurveyStatus,
  accepting: boolean,
  settings?: Pick<SurveySettings, 'startAt' | 'endAt'>,
): { label: string; type: 'default' | 'success' | 'warning' | 'info' } {
  if (status === 'draft') return { label: '草稿', type: 'default' }
  if (status === 'closed') return { label: '已关闭', type: 'warning' }
  if (accepting) return { label: '已发布', type: 'success' }
  const now = Date.now()
  if (settings?.startAt && Date.parse(settings.startAt) > now) {
    return { label: '未开始', type: 'info' }
  }
  if (settings?.endAt && Date.parse(settings.endAt) < now) {
    return { label: '已截止', type: 'warning' }
  }
  return { label: '已暂停', type: 'warning' }
}

export function findSubmissionAnswer(
  answers: Array<{ questionId: string; value: AnswerValue }>,
  questionId: string,
): AnswerValue | undefined {
  return answers.find((answer) => answer.questionId === questionId)?.value
}

export function answerDisplay(question: Question, value?: AnswerValue): string {
  if (!value) return ''
  switch (question.type) {
    case 'single':
    case 'select':
    case 'multiple': {
      const labels: string[] = []
      for (const option of question.options) {
        if (value.optionIds?.includes(option.id)) labels.push(option.label)
      }
      if (value.otherSelected) labels.push(`其它：${value.otherText || ''}`)
      return labels.join('；')
    }
    case 'text':
    case 'textarea':
      return value.text || ''
    case 'rating':
      return value.rating !== undefined && value.rating !== null ? `${value.rating} 分` : ''
  }
}

export function summarizeStatusCounts(items: SurveySummary[]): { total: number; published: number; responses: number } {
  return {
    total: items.length,
    published: items.filter((item) => item.status === 'published' && item.acceptingResponses).length,
    responses: items.reduce((sum, item) => sum + item.responseCount, 0),
  }
}
