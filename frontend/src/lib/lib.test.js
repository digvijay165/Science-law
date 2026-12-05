import { describe, expect, it } from 'vitest'
import { rules, validate } from './validate.js'
import { quickHelp } from './quickhelp.js'
import { normalizeError } from './api.js'
import { STATUS, toneOf } from '../components/StatusBadge.jsx'

describe('validate', () => {
  it('reports the first failing rule per field in both languages', () => {
    const errs = validate({ email: [rules.required, rules.email], name: [rules.required] }, { email: 'bad', name: 'Asha' })
    expect(Object.keys(errs)).toEqual(['email'])
    expect(errs.email).toHaveLength(2)
  })
  it('checks Indian mobile numbers and allows an empty optional phone', () => {
    expect(rules.phone('9876543210')).toBeNull()
    expect(rules.phone('')).toBeNull()
    expect(rules.phone('12345')).not.toBeNull()
    expect(rules.phone('1876543210')).not.toBeNull()
  })
  it('requires letters and numbers in passwords', () => {
    expect(rules.password('short1')).not.toBeNull()
    expect(rules.password('onlyletterslong')).not.toBeNull()
    expect(rules.password('Demo-pass-2026')).toBeNull()
  })
  it('accepts only http(s) links', () => {
    expect(rules.url('https://rajasthan.gov.in')).toBeNull()
    expect(rules.url('javascript:alert(1)')).not.toBeNull()
  })
})

describe('quickHelp (works without any AI)', () => {
  it('routes Hindi and English questions to the right page', () => {
    expect(quickHelp('आय प्रमाण पत्र कैसे बनवाएं').to).toBe('/certificates/income-certificate')
    expect(quickHelp('I got a lottery message asking for OTP').to).toBe('/cyber')
  })
  it('always returns a bilingual answer', () => {
    const r = quickHelp('xyz something unrelated')
    expect(r.en).toBeTruthy()
    expect(r.hi).toBeTruthy()
  })
})

describe('normalizeError', () => {
  it('turns a missing response into a network error', () => {
    expect(normalizeError(new Error('boom')).code).toBe('network')
  })
  it('keeps the backend bilingual message', () => {
    const e = normalizeError({ response: { status: 422, data: { error: { code: 'validation', en: 'Bad', hi: 'गलत', details: { a: 1 } } } } })
    expect(e).toMatchObject({ status: 422, code: 'validation', en: 'Bad', hi: 'गलत' })
  })
})

describe('StatusBadge never shows a false success', () => {
  const neverGreen = ['unavailable', 'not_configured', 'not_installed', 'unreachable', 'unsupported', 'unverified', 'never_verified', 'not_checked', 'blocked',
    'unknown', 'pending', 'suspicious', 'error', 'failed', 'changed', 'infected', 'dangerous']
  it.each(neverGreen)('%s is not a success tone', (s) => {
    expect(toneOf(s)).not.toBe('success')
  })
  it('treats "unreachable: <reason>" from the server as unavailable', () => {
    expect(toneOf('unreachable: dial tcp 127.0.0.1:3310')).toBe('unavailable')
  })
  it('treats any unknown status as neutral info, not success', () => {
    expect(toneOf('something_new')).toBe('info')
    expect(toneOf(undefined)).toBe('info')
  })
  it('only lists real positive outcomes as success', () => {
    const green = Object.entries(STATUS).filter(([, v]) => v[0] === 'success').map(([k]) => k)
    expect(green.sort()).toEqual(['approved', 'clean', 'done', 'intact', 'official', 'ok', 'potentially_eligible', 'safe', 'verified', 'verified_recently'].sort())
  })
})
