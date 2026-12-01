import { useRouterState } from '@tanstack/react-router'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { BRAND_CONFIG, ROUTE_TITLE_MAP } from '@/config/brand'
import { useSystemConfig } from '@/hooks/use-system-config'

/**
 * Keeps `document.title` synchronized with both the active route and the
 * configured brand/system name (`Page Title · Brand Name`).
 */
export function useDocumentTitle() {
  const { t } = useTranslation()
  const { systemName } = useSystemConfig()
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  useEffect(() => {
    const brandName = systemName?.trim() || BRAND_CONFIG.name
    const matched = ROUTE_TITLE_MAP.find(
      (item) => pathname === item.prefix || pathname.startsWith(`${item.prefix}/`)
    )

    const fullTitle = matched ? `${t(matched.titleKey)} · ${brandName}` : brandName
    document.title = fullTitle

    const metaTitle = document.querySelector<HTMLMetaElement>('meta[name="title"]')
    if (metaTitle) {
      metaTitle.setAttribute('content', fullTitle)
    }
  }, [pathname, systemName, t])
}
