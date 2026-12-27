import type {
  AdminInfo,
  AnswerInput,
  PublicSurvey,
  Question,
  SubmissionItem,
  SubmissionList,
  SubmitResult,
  SurveyDetail,
  SurveyPayload,
  SurveySummary,
  SurveySummaryResult,
} from '@/types'
import {
  b64urlDecode,
  b64urlEncode,
  canonicalQuery,
  canonicalRequest,
  canonicalResponse,
  fromUtf8,
  randomToken,
  sha256Hex,
  utf8,
} from './crypto'

const SESSION_STORAGE_KEY = 'iquery.signing.session.v1'
const SIGNATURE_WINDOW_MS = 5 * 60 * 1000
const SESSION_REFRESH_MARGIN_MS = 30 * 1000
const pinnedServerKey = (import.meta.env.VITE_SERVER_SIGNING_PUBLIC_KEY || '').trim()

const ALG_CLIENT_ECDSA = 'client-ecdsa-p256-sha256'
const ALG_SESSION_HMAC = 'session-hmac-sha256'
const ALG_SERVER_ECDSA = 'server-ecdsa-p256-sha256'

const PRODUCTION_FRONTEND_HOST = 'iquery.loshop.com.cn'
const PRODUCTION_API_BASE = 'https://iqueryapi.loshop.com.cn'
const LOCAL_FRONTEND_HOSTS = new Set(['localhost', '127.0.0.1', '::1', '[::1]'])

function trimBaseUrl(value: string | undefined): string {
  return (value || '').trim().replace(/\/+$/, '')
}

const configuredApiBase = trimBaseUrl(import.meta.env.VITE_API_BASE_URL)
const configuredDevApiBase = trimBaseUrl(import.meta.env.VITE_DEV_API_BASE)

function resolveApiBase(): string {
  if (configuredApiBase) return configuredApiBase
  const hostname = window.location.hostname.toLowerCase()
  if (hostname === PRODUCTION_FRONTEND_HOST) return PRODUCTION_API_BASE
  if (LOCAL_FRONTEND_HOSTS.has(hostname)) return configuredDevApiBase
  // Cloudflare Pages preview domains and other non-local hosts use production.
  return PRODUCTION_API_BASE
}

const API_BASE = resolveApiBase()

function apiUrl(pathWithQuery: string): URL {
  if (!API_BASE) return new URL(pathWithQuery, window.location.origin)
  return new URL(`${API_BASE}${pathWithQuery}`, window.location.origin)
}

export class ApiError extends Error {
  status: number
  code: string
  requestId?: string

  constructor(status: number, code: string, message: string, requestId?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.requestId = requestId
  }
}

interface Session {
  sessionId: string
  reqKey: CryptoKey
  respKey: CryptoKey
  expiresAt: number
}

interface StoredSession {
  sessionId: string
  reqKey: string
  respKey: string
  expiresAt: number
}

interface HandshakeData {
  sessionId: string
  serverEcdhPublicKey: string
  serverSigningPublicKey: string
  serverSigningKeyId: string
  serverNonce: string
  expiresAt: string
}

interface ApiEnvelope {
  data?: unknown
  error?: { code?: string; message?: string }
  requestId?: string
}

interface RequestOptions {
  query?: Record<string, string | number | null | undefined>
  body?: unknown
}

interface RawResponse {
  bytes: Uint8Array
  headers: Headers
}

interface SignedResult {
  status: number
  ok: boolean
  headers: Headers
  bytes: Uint8Array
  envelope: ApiEnvelope | null
}

let currentSession: Session | null | undefined
let handshakeInFlight: Promise<Session> | null = null
let authRequiredHandler: (() => void) | null = null
let authNotificationScheduled = false

export function setAuthRequiredHandler(handler: (() => void) | null): void {
  authRequiredHandler = handler
}

function notifyAuthRequired(): void {
  if (!authRequiredHandler || authNotificationScheduled) return
  authNotificationScheduled = true
  queueMicrotask(() => {
    authNotificationScheduled = false
    authRequiredHandler?.()
  })
}

function clearSession(): void {
  currentSession = null
  try {
    sessionStorage.removeItem(SESSION_STORAGE_KEY)
  } catch {
    // sessionStorage can be unavailable in hardened browser contexts.
  }
}

export function resetSigningSession(): void {
  clearSession()
}

function isCryptoAvailable(): boolean {
  return typeof window !== 'undefined' && window.isSecureContext && !!window.crypto?.subtle
}

function assertCryptoAvailable(): void {
  if (!isCryptoAvailable()) {
    throw new ApiError(
      0,
      'INSECURE_CONTEXT',
      '签名功能需要安全上下文，请通过 HTTPS 或 localhost 访问本系统。',
    )
  }
}

async function importHmacKey(raw: Uint8Array): Promise<CryptoKey> {
  return crypto.subtle.importKey(
    'raw',
    raw,
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign', 'verify'],
  )
}

async function importServerKey(publicKeyB64: string): Promise<CryptoKey> {
  return crypto.subtle.importKey(
    'spki',
    b64urlDecode(publicKeyB64),
    { name: 'ECDSA', namedCurve: 'P-256' },
    false,
    ['verify'],
  )
}

function readStoredSession(): StoredSession | null {
  try {
    const raw = sessionStorage.getItem(SESSION_STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<StoredSession>
    if (
      typeof parsed.sessionId !== 'string' ||
      typeof parsed.reqKey !== 'string' ||
      typeof parsed.respKey !== 'string' ||
      typeof parsed.expiresAt !== 'number'
    ) {
      return null
    }
    return parsed as StoredSession
  } catch {
    return null
  }
}

function persistSession(session: StoredSession): void {
  try {
    sessionStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session))
  } catch {
    // Keep the in-memory session when storage is blocked.
  }
}

async function getCurrentSession(): Promise<Session | null> {
  if (currentSession !== undefined) return currentSession
  const stored = readStoredSession()
  if (!stored) {
    currentSession = null
    return null
  }
  try {
    currentSession = {
      sessionId: stored.sessionId,
      reqKey: await importHmacKey(b64urlDecode(stored.reqKey)),
      respKey: await importHmacKey(b64urlDecode(stored.respKey)),
      expiresAt: stored.expiresAt,
    }
  } catch {
    clearSession()
    return null
  }
  return currentSession
}

function toApiError(payload: ApiEnvelope | null, status: number, fallbackRequestId?: string): ApiError {
  return new ApiError(
    status,
    payload?.error?.code || `HTTP_${status}`,
    payload?.error?.message || `请求失败（HTTP ${status}）`,
    payload?.requestId || fallbackRequestId,
  )
}

function normalizeError(error: unknown): ApiError {
  if (error instanceof ApiError) return error
  if (error instanceof Error) {
    return new ApiError(0, 'CLIENT_ERROR', error.message || '请求失败，请稍后重试')
  }
  return new ApiError(0, 'CLIENT_ERROR', '请求失败，请稍后重试')
}

async function safeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  try {
    return await fetch(input, init)
  } catch {
    throw new ApiError(0, 'NETWORK_ERROR', '网络连接失败，请检查网络后重试')
  }
}

async function readResponseBytes(response: Response): Promise<Uint8Array> {
  try {
    return new Uint8Array(await response.arrayBuffer())
  } catch {
    throw new ApiError(0, 'NETWORK_ERROR', '读取服务器响应失败，请重试')
  }
}

interface VerifyInput {
  status: number
  alg: string | null
  timestamp: string | null
  nonce: string | null
  signature: string | null
  serverKeyHeader: string | null
  requestNonce: string
  bodyHash: string
  respKey?: CryptoKey
}

async function verifySignedResponse(input: VerifyInput): Promise<void> {
  if (!input.alg || !input.timestamp || !input.nonce || !input.signature) {
    throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应缺少签名信息，请刷新页面重试')
  }
  const timestamp = Number(input.timestamp)
  if (!Number.isFinite(timestamp) || Math.abs(Date.now() - timestamp) > SIGNATURE_WINDOW_MS) {
    throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应时间戳无效，请检查系统时间后重试')
  }
  let signature: Uint8Array
  try {
    signature = b64urlDecode(input.signature)
  } catch {
    throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应签名格式无效')
  }
  const canonical = canonicalResponse({
    alg: input.alg,
    status: input.status,
    timestamp: input.timestamp,
    nonce: input.nonce,
    requestNonce: input.requestNonce,
    bodyHash: input.bodyHash,
  })

  let verified = false
  if (input.alg === ALG_SESSION_HMAC) {
    if (!input.respKey) {
      throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '缺少响应验签密钥，请刷新页面重试')
    }
    try {
      verified = await crypto.subtle.verify('HMAC', input.respKey, signature, utf8(canonical))
    } catch {
      verified = false
    }
  } else if (input.alg === ALG_SERVER_ECDSA) {
    const keyB64 = pinnedServerKey || input.serverKeyHeader
    if (!keyB64) {
      throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应缺少服务端公钥，请刷新页面重试')
    }
    if (pinnedServerKey && input.serverKeyHeader && input.serverKeyHeader !== pinnedServerKey) {
      throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '服务端签名公钥与固定公钥不一致')
    }
    try {
      const serverKey = await importServerKey(keyB64)
      verified = await crypto.subtle.verify(
        { name: 'ECDSA', hash: 'SHA-256' },
        serverKey,
        signature,
        utf8(canonical),
      )
    } catch {
      verified = false
    }
  } else {
    throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应使用了不受支持的签名算法')
  }

  if (!verified) {
    throw new ApiError(input.status, 'RESPONSE_SIGNATURE_INVALID', '响应签名校验失败，请刷新页面重试')
  }
}

async function verifyFetchResponse(
  session: Session | null,
  response: Response,
  bytes: Uint8Array,
  requestNonce: string,
): Promise<void> {
  const bodyHash = await sha256Hex(bytes)
  await verifySignedResponse({
    status: response.status,
    alg: response.headers.get('x-iq-alg'),
    timestamp: response.headers.get('x-iq-response-timestamp'),
    nonce: response.headers.get('x-iq-response-nonce'),
    signature: response.headers.get('x-iq-response-signature'),
    serverKeyHeader: response.headers.get('x-iq-server-key'),
    requestNonce,
    bodyHash,
    respKey: session?.respKey,
  })
}

async function createSession(): Promise<Session> {
  assertCryptoAvailable()
  let signingKeys: CryptoKeyPair
  let ecdhKeys: CryptoKeyPair
  try {
    signingKeys = (await crypto.subtle.generateKey(
      { name: 'ECDSA', namedCurve: 'P-256' },
      true,
      ['sign', 'verify'],
    )) as CryptoKeyPair
    ecdhKeys = (await crypto.subtle.generateKey(
      { name: 'ECDH', namedCurve: 'P-256' },
      true,
      ['deriveBits'],
    )) as CryptoKeyPair
  } catch {
    throw new ApiError(0, 'CRYPTO_UNAVAILABLE', '当前浏览器不支持签名所需的加密能力，请更换现代浏览器。')
  }

  const clientSigningKey = b64urlEncode(
    new Uint8Array(await crypto.subtle.exportKey('spki', signingKeys.publicKey)),
  )
  const clientEcdhKey = b64urlEncode(
    new Uint8Array(await crypto.subtle.exportKey('raw', ecdhKeys.publicKey)),
  )
  const timestamp = Date.now()
  const nonce = randomToken(16)
  const bodyText = JSON.stringify({ clientSigningKey, clientEcdhKey, timestamp, nonce })
  const bodyBytes = utf8(bodyText)
  const url = apiUrl('/api/v1/handshake')
  const canonical = canonicalRequest({
    alg: ALG_CLIENT_ECDSA,
    method: 'POST',
    host: url.host,
    path: url.pathname,
    query: canonicalQuery(url.search),
    timestamp,
    nonce,
    sessionId: '',
    bodyHash: await sha256Hex(bodyBytes),
  })
  const signature = await crypto.subtle.sign(
    { name: 'ECDSA', hash: 'SHA-256' },
    signingKeys.privateKey,
    utf8(canonical),
  )
  const response = await safeFetch(url.href, {
    method: 'POST',
    credentials: 'include',
    cache: 'no-store',
    headers: {
      'Content-Type': 'application/json',
      'X-IQ-Alg': ALG_CLIENT_ECDSA,
      'X-IQ-Timestamp': String(timestamp),
      'X-IQ-Nonce': nonce,
      'X-IQ-Signature': b64urlEncode(new Uint8Array(signature)),
    },
    body: bodyText,
  })
  const bytes = await readResponseBytes(response)
  await verifyFetchResponse(null, response, bytes, nonce)
  const serverKeyHeader = response.headers.get('x-iq-server-key') || ''

  let payload: ApiEnvelope
  try {
    payload = JSON.parse(fromUtf8(bytes)) as ApiEnvelope
  } catch {
    throw new ApiError(response.status, 'INVALID_RESPONSE', '服务器返回了无法解析的内容')
  }
  if (!response.ok) throw toApiError(payload, response.status)

  const data = payload.data as HandshakeData | undefined
  if (
    !data ||
    typeof data.sessionId !== 'string' ||
    typeof data.serverEcdhPublicKey !== 'string' ||
    typeof data.serverSigningPublicKey !== 'string' ||
    typeof data.serverNonce !== 'string' ||
    typeof data.expiresAt !== 'string'
  ) {
    throw new ApiError(response.status, 'INVALID_RESPONSE', '握手响应格式不正确')
  }
  const verifiedKey = pinnedServerKey || serverKeyHeader
  if (!verifiedKey || data.serverSigningPublicKey !== verifiedKey) {
    throw new ApiError(response.status, 'RESPONSE_SIGNATURE_INVALID', '握手响应中的服务端公钥与验签公钥不一致')
  }
  const expiresAt = Date.parse(data.expiresAt)
  if (!Number.isFinite(expiresAt)) {
    throw new ApiError(response.status, 'INVALID_RESPONSE', '握手响应有效期格式不正确')
  }

  let serverEcdhKey: CryptoKey
  let sharedBits: ArrayBuffer
  let hkdfKey: CryptoKey
  try {
    serverEcdhKey = await crypto.subtle.importKey(
      'raw',
      b64urlDecode(data.serverEcdhPublicKey),
      { name: 'ECDH', namedCurve: 'P-256' },
      false,
      [],
    )
    sharedBits = await crypto.subtle.deriveBits(
      { name: 'ECDH', public: serverEcdhKey },
      ecdhKeys.privateKey,
      256,
    )
    hkdfKey = await crypto.subtle.importKey('raw', sharedBits, 'HKDF', false, ['deriveBits'])
  } catch {
    throw new ApiError(response.status, 'HANDSHAKE_FAILED', '密钥协商失败，请刷新页面重试')
  }
  const salt = utf8(`${nonce}|${data.serverNonce}`)
  let requestBits: ArrayBuffer
  let responseBits: ArrayBuffer
  try {
    requestBits = await crypto.subtle.deriveBits(
      { name: 'HKDF', hash: 'SHA-256', salt, info: utf8('iquery/v1/request') },
      hkdfKey,
      256,
    )
    responseBits = await crypto.subtle.deriveBits(
      { name: 'HKDF', hash: 'SHA-256', salt, info: utf8('iquery/v1/response') },
      hkdfKey,
      256,
    )
  } catch {
    throw new ApiError(response.status, 'HANDSHAKE_FAILED', '会话密钥派生失败，请刷新页面重试')
  }
  const requestKeyBytes = new Uint8Array(requestBits)
  const responseKeyBytes = new Uint8Array(responseBits)
  const session: Session = {
    sessionId: data.sessionId,
    reqKey: await importHmacKey(requestKeyBytes),
    respKey: await importHmacKey(responseKeyBytes),
    expiresAt,
  }
  persistSession({
    sessionId: session.sessionId,
    reqKey: b64urlEncode(requestKeyBytes),
    respKey: b64urlEncode(responseKeyBytes),
    expiresAt,
  })
  return session
}

async function ensureSession(): Promise<Session> {
  assertCryptoAvailable()
  const existing = await getCurrentSession()
  if (existing && existing.expiresAt - Date.now() > SESSION_REFRESH_MARGIN_MS) {
    return existing
  }
  if (existing) clearSession()
  if (handshakeInFlight) return handshakeInFlight

  const promise = createSession()
  handshakeInFlight = promise
  try {
    const session = await promise
    currentSession = session
    return session
  } finally {
    if (handshakeInFlight === promise) handshakeInFlight = null
  }
}

function buildQueryString(query?: RequestOptions['query']): string {
  if (!query) return ''
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) continue
    params.set(key, String(value))
  }
  const serialized = params.toString()
  return serialized ? `?${serialized}` : ''
}

async function sendSigned(
  session: Session,
  method: string,
  path: string,
  options: RequestOptions = {},
): Promise<SignedResult> {
  const query: NonNullable<RequestOptions['query']> = { ...(options.query ?? {}) }
  if (method.toUpperCase() === 'GET') {
    // Every API GET carries a fresh cache-busting parameter. It is part of the
    // canonical query, so it is covered by the request signature as well.
    query.ran = randomToken(8)
  }
  const url = apiUrl(`${path}${buildQueryString(query)}`)
  const timestamp = Date.now()
  const nonce = randomToken(16)
  const hasBody = options.body !== undefined
  const bodyText = hasBody ? JSON.stringify(options.body) : ''
  const bodyBytes = utf8(bodyText)
  const canonical = canonicalRequest({
    alg: ALG_SESSION_HMAC,
    method,
    host: url.host,
    path: url.pathname,
    query: canonicalQuery(url.search),
    timestamp,
    nonce,
    sessionId: session.sessionId,
    bodyHash: await sha256Hex(bodyBytes),
  })
  const signature = await crypto.subtle.sign('HMAC', session.reqKey, utf8(canonical))
  const headers: Record<string, string> = {
    'X-IQ-Alg': ALG_SESSION_HMAC,
    'X-IQ-Session': session.sessionId,
    'X-IQ-Timestamp': String(timestamp),
    'X-IQ-Nonce': nonce,
    'X-IQ-Signature': b64urlEncode(new Uint8Array(signature)),
  }
  if (hasBody) headers['Content-Type'] = 'application/json'

  const response = await safeFetch(url.href, {
    method,
    headers,
    credentials: 'include',
    cache: 'no-store',
    body: hasBody ? bodyText : undefined,
  })
  const bytes = await readResponseBytes(response)
  await verifyFetchResponse(session, response, bytes, nonce)

  let envelope: ApiEnvelope | null = null
  if ((response.headers.get('content-type') || '').includes('application/json')) {
    try {
      envelope = JSON.parse(fromUtf8(bytes)) as ApiEnvelope
    } catch {
      envelope = null
    }
  }
  return {
    status: response.status,
    ok: response.ok,
    headers: response.headers,
    bytes,
    envelope,
  }
}

function isSessionSignatureError(code: string): boolean {
  return code.startsWith('SIGN_') || code === 'SIGNATURE_INVALID'
}

async function request<T>(
  method: string,
  path: string,
  options: RequestOptions & { raw?: boolean } = {},
): Promise<T> {
  let retried = false
  for (;;) {
    let session: Session
    try {
      session = await ensureSession()
    } catch (error) {
      throw normalizeError(error)
    }

    let result: SignedResult
    try {
      result = await sendSigned(session, method, path, options)
    } catch (error) {
      throw normalizeError(error)
    }

    if (result.ok) {
      if (options.raw) {
        return { bytes: result.bytes, headers: result.headers } as T
      }
      if (result.envelope && 'data' in result.envelope) {
        return result.envelope.data as T
      }
      throw new ApiError(result.status, 'INVALID_RESPONSE', '服务器响应格式不正确')
    }

    const error = toApiError(result.envelope, result.status, result.headers.get('x-request-id') || undefined)
    if (!retried && isSessionSignatureError(error.code)) {
      retried = true
      clearSession()
      continue
    }
    if (error.code === 'AUTH_REQUIRED' || error.code === 'AUTH_SESSION_EXPIRED') {
      notifyAuthRequired()
    }
    throw error
  }
}

function surveyPath(id: string, suffix = ''): string {
  return `/api/v1/admin/surveys/${encodeURIComponent(id)}${suffix}`
}

async function downloadCsv(surveyId: string, title: string): Promise<void> {
  const response = await request<RawResponse>('GET', surveyPath(surveyId, '/export'), {
    query: { format: 'csv' },
    raw: true,
  })
  let filename = `${title.replace(/[\\/:*?"<>|]/g, '_').trim() || 'survey'}.csv`
  const disposition = response.headers.get('content-disposition') || ''
  const utf8Match = /filename\*=UTF-8''([^;]+)/i.exec(disposition)
  const plainMatch = /filename="?([^";]+)"?/i.exec(disposition)
  if (utf8Match) {
    try {
      filename = decodeURIComponent(utf8Match[1])
    } catch {
      // Keep the locally generated filename.
    }
  } else if (plainMatch) {
    filename = plainMatch[1]
  }
  const bytes = new Uint8Array(response.bytes)
  const blob = new Blob([bytes], { type: 'text/csv;charset=utf-8' })
  const objectUrl = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = objectUrl
  link.download = filename
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000)
}

export const api = {
  login(username: string, password: string): Promise<AdminInfo> {
    return request<AdminInfo>('POST', '/api/v1/admin/session', { body: { username, password } })
  },

  async logout(): Promise<void> {
    try {
      await request<{ ok: boolean }>('DELETE', '/api/v1/admin/session')
    } finally {
      clearSession()
    }
  },

  me(): Promise<AdminInfo> {
    return request<AdminInfo>('GET', '/api/v1/admin/me')
  },

  async listSurveys(): Promise<SurveySummary[]> {
    const result = await request<{ items: SurveySummary[] }>('GET', '/api/v1/admin/surveys')
    return result.items
  },

  createSurvey(payload: SurveyPayload): Promise<SurveyDetail> {
    return request<SurveyDetail>('POST', '/api/v1/admin/surveys', { body: payload })
  },

  getSurvey(id: string): Promise<SurveyDetail> {
    return request<SurveyDetail>('GET', surveyPath(id))
  },

  updateSurvey(id: string, payload: SurveyPayload): Promise<SurveyDetail> {
    return request<SurveyDetail>('PATCH', surveyPath(id), { body: payload })
  },

  deleteSurvey(id: string): Promise<{ ok: boolean }> {
    return request<{ ok: boolean }>('DELETE', surveyPath(id))
  },

  publishSurvey(id: string): Promise<SurveyDetail> {
    return request<SurveyDetail>('POST', surveyPath(id, '/publish'))
  },

  closeSurvey(id: string): Promise<SurveyDetail> {
    return request<SurveyDetail>('POST', surveyPath(id, '/close'))
  },

  reopenSurvey(id: string): Promise<SurveyDetail> {
    return request<SurveyDetail>('POST', surveyPath(id, '/reopen'))
  },

  duplicateSurvey(id: string): Promise<SurveyDetail> {
    return request<SurveyDetail>('POST', surveyPath(id, '/duplicate'))
  },

  getPublicSurvey(code: string): Promise<PublicSurvey> {
    return request<PublicSurvey>('GET', `/api/v1/public/surveys/${encodeURIComponent(code)}`)
  },

  submitPublic(code: string, answers: AnswerInput[], durationMs: number): Promise<SubmitResult> {
    return request<SubmitResult>('POST', `/api/v1/public/surveys/${encodeURIComponent(code)}/submissions`, {
      body: { answers, durationMs: Math.max(0, Math.round(durationMs)) },
    })
  },

  getSummary(id: string): Promise<SurveySummaryResult> {
    return request<SurveySummaryResult>('GET', surveyPath(id, '/results/summary'))
  },

  getSubmissions(id: string, page: number, pageSize: number): Promise<SubmissionList> {
    return request<SubmissionList>('GET', surveyPath(id, '/results/submissions'), {
      query: { page, pageSize },
    })
  },

  getSubmission(id: string, submissionId: string): Promise<SubmissionItem> {
    return request<SubmissionItem>(
      'GET',
      surveyPath(id, `/results/submissions/${encodeURIComponent(submissionId)}`),
    )
  },

  downloadCsv,
}

export type { Question }
