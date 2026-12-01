import { Link } from '@tanstack/react-router'
import { ArrowUpRight, Wallet } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from '@/components/ui/sidebar'
import { useIsSidebarModuleVisible } from '@/hooks/use-sidebar-config'
import { formatQuotaWithCurrency } from '@/lib/currency'
import { useAuthStore } from '@/stores/auth-store'

/**
 * Compact balance card anchored at the bottom of the floating sidebar.
 * Automatically collapses into a single icon button when the sidebar is in icon mode.
 */
export function SidebarQuotaCard() {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.auth.user)
  const isWalletVisible = useIsSidebarModuleVisible('/wallet')

  if (!user || !isWalletVisible) {
    return null
  }

  const formattedBalance = formatQuotaWithCurrency(user.quota)

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <SidebarMenuButton
          size='lg'
          tooltip={`${t('Balance')}: ${formattedBalance}`}
          className='liquid-glass-pill group h-auto rounded-2xl px-3 py-2.5 transition-all active:scale-[0.98] group-data-[collapsible=icon]:size-9 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-0'
          render={<Link to='/wallet' />}
        >
          <div className='bg-primary/12 text-primary flex size-8 shrink-0 items-center justify-center rounded-xl'>
            <Wallet className='size-4' />
          </div>
          <div className='flex min-w-0 flex-1 flex-col text-start group-data-[collapsible=icon]:hidden'>
            <span className='text-muted-foreground text-[11px] font-medium'>
              {t('Balance')}
            </span>
            <span className='text-foreground truncate font-mono text-sm font-semibold tabular-nums'>
              {formattedBalance}
            </span>
          </div>
          <ArrowUpRight className='text-muted-foreground group-hover:text-foreground size-3.5 shrink-0 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-data-[collapsible=icon]:hidden' />
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
