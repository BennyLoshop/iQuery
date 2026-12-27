const encoder = new TextEncoder()
const decoder = new TextDecoder()

export function utf8(value: string): Uint8Array {
  return encoder.encode(value)
}

export function fromUtf8(bytes: Uint8Array): string {
  return decoder.decode(bytes)
}

export function b64urlEncode(bytes: Uint8Array): string {
  let binary = ''
  for (let i = 0; i < bytes.length; i += 1) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '')
}

export function b64urlDecode(value: string): Uint8Array {
  const normalized = value.replace(/-/g, '+').replace(/_/g, '/')
  const padded = normalized.padEnd(Math.ceil(normalized.length / 4) * 4, '=')
  const binary = atob(padded)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes
}

export function randomBytes(length: number): Uint8Array {
  const bytes = new Uint8Array(length)
  crypto.getRandomValues(bytes)
  return bytes
}

export function randomToken(length = 16): string {
  return b64urlEncode(randomBytes(length))
}

export function toHex(bytes: Uint8Array): string {
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
}

export async function sha256Hex(bytes: Uint8Array): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', bytes)
  return toHex(new Uint8Array(digest))
}

export async function sha256Bytes(bytes: Uint8Array): Promise<Uint8Array> {
  const digest = await crypto.subtle.digest('SHA-256', bytes)
  return new Uint8Array(digest)
}

export function canonicalRequest(input: {
  alg: string
  method: string
  host: string
  path: string
  query: string
  timestamp: number
  nonce: string
  sessionId: string
  bodyHash: string
}): string {
  return [
    'IQ-REQ-V1',
    input.alg,
    input.method.toUpperCase(),
    input.host.toLowerCase(),
    input.path,
    input.query,
    String(input.timestamp),
    input.nonce,
    input.sessionId,
    input.bodyHash,
  ].join('\n')
}

export function canonicalResponse(input: {
  alg: string
  status: number
  timestamp: string
  nonce: string
  requestNonce: string
  bodyHash: string
}): string {
  return [
    'IQ-RESP-V1',
    input.alg,
    String(input.status),
    input.timestamp,
    input.nonce,
    input.requestNonce,
    input.bodyHash,
  ].join('\n')
}

export function canonicalQuery(search: string): string {
  const raw = search.startsWith('?') ? search.slice(1) : search
  if (!raw) return ''
  return raw
    .split('&')
    .filter(Boolean)
    .sort()
    .join('&')
}
