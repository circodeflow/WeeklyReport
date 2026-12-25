import { useMemo } from 'react'
// Localization is intentionally disabled for this generated page, so visible copy stays literal and only locale-sensitive formatting remains available.

type TranslationParams = Record<string, string | number | boolean | null | undefined>
type LocaleDirection = 'ltr' | 'rtl'

const DEFAULT_LOCALE = 'zh-CN'
const DEFAULT_TEXT_EXPANSION_MULTIPLIER = 1

function resolveLocale() {
  if (typeof document !== 'undefined') {
    const documentLocale = String(document.documentElement.lang || '').trim()
    if (documentLocale) return documentLocale
  }
  if (typeof navigator !== 'undefined') {
    const navigatorLocale = String(navigator.language || '').trim()
    if (navigatorLocale) return navigatorLocale
  }
  return DEFAULT_LOCALE
}

function resolveDirection(locale: string): LocaleDirection {
  if (typeof document !== 'undefined') {
    return document.documentElement.dir === 'rtl' ? 'rtl' : 'ltr'
  }
  return String(locale || '').toLowerCase().startsWith('ar') ? 'rtl' : 'ltr'
}

function interpolate(template: string, params?: TranslationParams) {
  if (!params) return template
  return template.replace(/\{(\w+)\}/g, (_, key: string) => {
    const value = params[key]
    return value == null ? '' : String(value)
  })
}

function formatDateValue(value: string | number | Date, locale: string, options?: Intl.DateTimeFormatOptions) {
  return new Intl.DateTimeFormat(locale, options).format(new Date(value))
}

function formatNumberValue(value: number, locale: string, options?: Intl.NumberFormatOptions) {
  return new Intl.NumberFormat(locale, options).format(value)
}

function formatCurrencyValue(value: number, currency: string, locale: string, options?: Omit<Intl.NumberFormatOptions, 'style' | 'currency'>) {
  return new Intl.NumberFormat(locale, {
    style: 'currency',
    currency,
    ...options,
  }).format(value)
}

function formatPercentValue(value: number, locale: string, options?: Omit<Intl.NumberFormatOptions, 'style'>) {
  return new Intl.NumberFormat(locale, {
    style: 'percent',
    ...options,
  }).format(value)
}

export function useTranslation() {
  return useMemo(() => {
    const locale = resolveLocale()
    const dir = resolveDirection(locale)
    return {
      locale,
      dir,
      t: (key: string, params?: TranslationParams) => interpolate(key, params),
      formatDate: (value: string | number | Date, options?: Intl.DateTimeFormatOptions) =>
        formatDateValue(value, locale, options),
      formatNumber: (value: number, options?: Intl.NumberFormatOptions) =>
        formatNumberValue(value, locale, options),
      formatCurrency: (value: number, currency: string, options?: Omit<Intl.NumberFormatOptions, 'style' | 'currency'>) =>
        formatCurrencyValue(value, currency, locale, options),
      formatPercent: (value: number, options?: Omit<Intl.NumberFormatOptions, 'style'>) =>
        formatPercentValue(value, locale, options),
      setLocale: (nextLocale?: string) => String(nextLocale || locale),
      textExpansionMultiplier: DEFAULT_TEXT_EXPANSION_MULTIPLIER,
    }
  }, [])
}
