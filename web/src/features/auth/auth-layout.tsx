/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { LanguageSwitcher } from '@/components/language-switcher'
import { GlassSurface } from '@/components/liquid-glass'
import { ThemeSwitch } from '@/components/theme-switch'
import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout(props: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div className='relative flex min-h-svh w-full flex-col justify-between overflow-x-clip px-4 py-5 sm:px-6 sm:py-7'>
      {/* Top floating glass utility island */}
      <header className='mx-auto flex w-full max-w-5xl items-center justify-between gap-3'>
        <Link
          to='/'
          className='liquid-glass-pill group flex items-center gap-2.5 rounded-full py-1.5 pr-4 pl-2 transition-all duration-200 hover:-translate-y-0.5'
        >
          <div className='relative size-7 shrink-0 overflow-hidden rounded-full'>
            {loading ? (
              <Skeleton className='absolute inset-0 rounded-full' />
            ) : (
              <img
                src={logo}
                alt={t('Logo')}
                className='size-7 rounded-full object-cover transition-transform duration-300 group-hover:scale-105'
              />
            )}
          </div>
          {loading ? (
            <Skeleton className='h-4 w-20 rounded-full' />
          ) : (
            <span className='max-w-44 truncate text-sm font-semibold tracking-tight'>
              {systemName}
            </span>
          )}
        </Link>

        <GlassSurface
          variant='pill'
          className='flex items-center gap-1 px-1.5 py-1'
        >
          <LanguageSwitcher />
          <ThemeSwitch />
        </GlassSurface>
      </header>

      {/* Centered sculptural Liquid Glass prism container */}
      <main className='my-auto flex w-full items-center justify-center py-8'>
        <div className='relative w-full max-w-[468px]'>
          <div
            aria-hidden='true'
            className='from-foreground/8 to-foreground/4 pointer-events-none absolute -inset-3 -z-10 rounded-[36px] bg-gradient-to-br via-transparent opacity-60 blur-2xl dark:opacity-45'
          />
          <GlassSurface variant='chrome' className='rounded-[28px] p-6 sm:p-8'>
            {props.children}
          </GlassSurface>
        </div>
      </main>

      <div aria-hidden='true' className='h-4' />
    </div>
  )
}
