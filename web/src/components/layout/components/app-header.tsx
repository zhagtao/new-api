import { useRouterState } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ConfigDrawer } from '@/components/config-drawer'
import { NotificationPopover } from '@/components/notification-popover'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { Search } from '@/components/search'
import { ROUTE_TITLE_MAP } from '@/config/brand'
import { useNotifications } from '@/hooks/use-notifications'

import type { TopNavLink } from '../types'
import { Header } from './header'

type AppHeaderProps = {
  navLinks?: TopNavLink[]
  showTopNav?: boolean
  leftContent?: React.ReactNode
  showSearch?: boolean
  rightContent?: React.ReactNode
  showNotifications?: boolean
  showConfigDrawer?: boolean
  showProfileDropdown?: boolean
}

/**
 * Minimal contextual console header paired with the floating macOS-style sidebar.
 * Displays the active page title on the left and a compact command/utility cluster on the right.
 */
export function AppHeader(props: AppHeaderProps) {
  const { t } = useTranslation()
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const notifications = useNotifications()

  const showSearch = props.showSearch ?? true
  const showNotifications = props.showNotifications ?? true
  const showConfigDrawer = props.showConfigDrawer ?? true
  const showProfileDropdown = props.showProfileDropdown ?? true

  const matchedRoute = ROUTE_TITLE_MAP.find(
    (item) => pathname === item.prefix || pathname.startsWith(`${item.prefix}/`)
  )
  const pageTitle = matchedRoute ? t(matchedRoute.titleKey) : ''

  return (
    <Header>
      <div className='flex min-w-0 flex-1 items-center gap-2'>
        {pageTitle && (
          <span className='text-foreground truncate text-sm font-semibold tracking-tight'>
            {pageTitle}
          </span>
        )}
        {props.leftContent ? (
          <div className='ms-1 flex items-center'>{props.leftContent}</div>
        ) : null}
      </div>

      {props.rightContent ?? (
        <div className='ms-auto flex shrink-0 items-center gap-1.5 sm:gap-2'>
          {showSearch && (
            <Search className='w-8 flex-none [&>span]:hidden sm:w-48 sm:[&>span]:inline lg:w-60' />
          )}
          {showNotifications && (
            <NotificationPopover
              open={notifications.popoverOpen}
              onOpenChange={notifications.setPopoverOpen}
              unreadCount={notifications.unreadCount}
              activeTab={notifications.activeTab}
              onTabChange={notifications.setActiveTab}
              notice={notifications.notice}
              announcements={notifications.announcements}
              loading={notifications.loading}
            />
          )}
          {showConfigDrawer && <ConfigDrawer />}
          {showProfileDropdown && <ProfileDropdown />}
        </div>
      )}
    </Header>
  )
}
