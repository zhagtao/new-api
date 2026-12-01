/*
 * Centralized brand identity configuration.
 * Change these values to rebrand the entire frontend in one place.
 */

export const BRAND_CONFIG = {
  /** Default brand name used before or when backend `system_name` is unset */
  name: 'Prism API',
  /** Short tagline used in footer and auth views */
  tagline: 'Unified AI Model Gateway',
  /** Default meta description */
  description:
    'Route, observe, and scale multi-provider AI workloads through a single unified API.',
  /** Default brand mark asset */
  logo: '/brand-mark.svg',
  /** Default docs route when backend `docs_link` is unset */
  docsFallbackRoute: '/models',
} as const

/**
 * Maps top-level route path prefixes to i18n title keys for dynamic `document.title`.
 */
export const ROUTE_TITLE_MAP: ReadonlyArray<{
  prefix: string
  titleKey: string
}> = [
  { prefix: '/dashboard', titleKey: 'Dashboard' },
  { prefix: '/keys', titleKey: 'API Keys' },
  { prefix: '/playground', titleKey: 'Playground' },
  { prefix: '/models', titleKey: 'Models' },
  { prefix: '/pricing', titleKey: 'Pricing' },
  { prefix: '/usage-logs', titleKey: 'Usage Logs' },
  { prefix: '/wallet', titleKey: 'Wallet' },
  { prefix: '/subscriptions', titleKey: 'Subscriptions' },
  { prefix: '/channels', titleKey: 'Channels' },
  { prefix: '/users', titleKey: 'Users' },
  { prefix: '/redemption-codes', titleKey: 'Redemption Codes' },
  { prefix: '/rankings', titleKey: 'Rankings' },
  { prefix: '/model-pricing', titleKey: 'Model Pricing' },
  { prefix: '/task-plugins', titleKey: 'Task Plugins' },
  { prefix: '/performance-metrics', titleKey: 'Performance Metrics' },
  { prefix: '/system-settings', titleKey: 'System Settings' },
  { prefix: '/system-info', titleKey: 'System Info' },
  { prefix: '/profile', titleKey: 'Profile' },
  { prefix: '/security', titleKey: 'Security' },
  { prefix: '/about', titleKey: 'About' },
  { prefix: '/sign-in', titleKey: 'Sign in' },
  { prefix: '/sign-up', titleKey: 'Sign up' },
  { prefix: '/forgot-password', titleKey: 'Forgot Password' },
]

export function isDefaultBrandLogo(url?: string | null): boolean {
  if (!url) return true
  const trimmed = url.trim()
  return (
    trimmed === '' ||
    trimmed === '/logo.png' ||
    trimmed === 'logo.png' ||
    trimmed === BRAND_CONFIG.logo
  )
}
