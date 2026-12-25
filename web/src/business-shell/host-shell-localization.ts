import { useMemo } from 'react'
// Localization is intentionally disabled for the formal host shell, so the locale switcher stays hidden and visible copy remains literal.

type TranslationParams = Record<string, string | number | boolean | null | undefined>
type LocaleDirection = 'ltr' | 'rtl'
type LocaleOption = { id: string; nativeLabel: string }

const DEFAULT_LOCALE = 'zh-CN'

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

export function useHostShellLocalization() {
  return useMemo(() => {
    const locale = resolveLocale()
    return {
      dir: resolveDirection(locale),
      locale,
      setLocale: (nextLocale?: string) => String(nextLocale || locale),
      t: (key: string, params?: TranslationParams) => interpolate(key, params),
      localeSwitcherEnabled: false,
      localeOptions: [] as LocaleOption[],
      languageFieldLabel: 'Language',
      userCenterLabel: '用户中心',
    }
  }, [])
}
