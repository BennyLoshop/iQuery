export type QuestionType = 'single' | 'multiple' | 'text' | 'textarea' | 'rating' | 'select'
export type SurveyStatus = 'draft' | 'published' | 'closed'

export interface QuestionOption {
  id: string
  label: string
}

export interface QuestionValidation {
  minSelected: number | null
  maxSelected: number | null
  minLength: number | null
  maxLength: number | null
}

export interface Question {
  id: string
  type: QuestionType
  title: string
  description: string
  required: boolean
  position: number
  options: QuestionOption[]
  allowOther: boolean
  otherMaxLength: number
  ratingScale: number
  validation: QuestionValidation
}

export interface SurveySettings {
  thankYouText: string
  startAt: string | null
  endAt: string | null
}

export interface SurveyPayload {
  title: string
  description: string
  settings: SurveySettings
  questions: Question[]
}

export interface SurveyDetail extends SurveyPayload {
  id: string
  code: string
  status: SurveyStatus
  responseCount: number
  acceptingResponses: boolean
  publishedAt: string | null
  closedAt: string | null
  createdAt: string
  updatedAt: string
}

export interface SurveySummary {
  id: string
  code: string
  title: string
  status: SurveyStatus
  responseCount: number
  acceptingResponses: boolean
  publishedAt: string | null
  closedAt: string | null
  createdAt: string
  updatedAt: string
  settings: SurveySettings
}

export interface PublicSurvey {
  code: string
  title: string
  description: string
  thankYouText: string
  questions: Question[]
}

export interface AdminInfo {
  username: string
}

export interface AnswerInput {
  questionId: string
  optionIds?: string[]
  text?: string
  rating?: number | null
  otherSelected?: boolean
  otherText?: string
}

export interface AnswerValue {
  optionIds?: string[]
  text?: string
  rating?: number
  otherSelected?: boolean
  otherText?: string
}

export interface SubmissionAnswer {
  questionId: string
  value: AnswerValue
}

export interface SubmissionItem {
  id: string
  submittedAt: string
  durationMs: number
  answers: SubmissionAnswer[]
}

export interface SubmissionList {
  items: SubmissionItem[]
  total: number
  page: number
  pageSize: number
}

export interface SubmitResult {
  submissionId: string
  submittedAt: string
  thankYouText: string
}

export interface OptionStat {
  optionId: string
  label: string
  count: number
  percent: number
}

export interface OtherAnswerStat {
  text: string
  count: number
}

export interface RatingStat {
  score: number
  count: number
  percent: number
}

export interface QuestionSummary {
  questionId: string
  type: QuestionType
  title: string
  answeredCount: number
  options: OptionStat[]
  otherCount: number
  otherPercent: number
  otherAnswers: OtherAnswerStat[]
  ratingCounts: RatingStat[]
  ratingAverage: number | null
  textAnswers: string[]
  textTotal: number
  truncated: boolean
}

export interface SurveySummaryResult {
  surveyId: string
  responseCount: number
  questions: QuestionSummary[]
}

export interface SurveyFormValues {
  title: string
  description: string
  thankYouText: string
  startAtMs: number | null
  endAtMs: number | null
}
