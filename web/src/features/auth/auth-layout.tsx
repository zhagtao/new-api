import { Link } from '@tanstack/react-router'
import { Layers, ShieldCheck, Zap } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { BrandMark } from '@/components/brand-mark'
import { LanguageSwitcher } from '@/components/language-switcher'
import { GlassSurface } from '@/components/liquid-glass'
import { ThemeSwitch } from '@/components/theme-switch'
import { Skeleton } from '@/components/ui/skeleton'
import { BRAND_CONFIG } from '@/config/brand'
import { useSystemConfig } from '@/hooks/use-system-config'

type AuthLayoutProps = {
  children: React.ReactNode
}

const PROVIDER_PILLS = ['OpenAI', 'Claude', 'Gemini', 'DeepSeek', 'Qwen']

export function AuthLayout(props: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()
  const displayName = systemName || BRAND_CONFIG.name

  const highlights = [
    {
      icon: Layers,
      title: t('Multi-Protocol Routing'),
      desc: t('One endpoint compatible with OpenAI, Anthropic, and Gemini SDKs.'),
    },
    {
      icon: Zap,
      title: t('Low-Latency Failover'),
      desc: t('Automatic channel health checks and seamless upstream fallback.'),
    },
    {
      icon: ShieldCheck,
      title: t('Granular Key Governance'),
      desc: t('Per-key quotas, model allowlists, and real-time cost observability.'),
    },
  ]

  return (
    <div className='relative flex min-h-svh w-full flex-col justify-between overflow-x-clip px-4 py-5 sm:px-6 sm:py-7'>
      {/* Top floating glass utility bar */}
      <header className='mx-auto flex w-full max-w-6xl items-center justify-between gap-3'>
        <Link
          to='/'
          className='liquid-glass-pill group flex items-center gap-2.5 rounded-full py-1.5 pr-4 pl-2 transition-all duration-200 hover:-translate-y-0.5'
        >
          <div className='relative size-7 shrink-0 overflow-hidden rounded-lg'>
            {loading ? (
              <Skeleton className='absolute inset-0 rounded-lg' />
            ) : (
              <BrandMark
                src={logo}
                alt={displayName}
                className='size-7 rounded-lg transition-transform duration-300 group-hover:scale-105'
              />
            )}
          </div>
          {loading ? (
            <Skeleton className='h-4 w-20 rounded-full' />
          ) : (
            <span className='max-w-44 truncate text-sm font-semibold tracking-tight'>
              {displayName}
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

      {/* Split-screen Liquid Glass showcase + auth card */}
      <main className='mx-auto my-auto grid w-full max-w-6xl grid-cols-1 items-center gap-8 py-8 lg:grid-cols-12 lg:gap-12'>
        {/* Brand showcase (desktop) */}
        <div className='hidden flex-col justify-center lg:col-span-6 lg:flex'>
          <GlassSurface
            variant='card'
            className='relative overflow-hidden rounded-[32px] p-9'
          >
            <div className='mb-6 inline-flex items-center gap-2 rounded-full border border-(--glass-border) bg-(--glass-input-bg) px-3.5 py-1 text-xs font-medium text-foreground/80'>
              <span className='size-1.5 rounded-full bg-emerald-500' />
              <span>{t(BRAND_CONFIG.tagline)}</span>
            </div>

            <h1 className='text-3xl leading-[1.16] font-bold tracking-[-0.03em] text-balance xl:text-4xl'>
              {t('One Gateway.')}
              <br />
              <span className='text-foreground/55'>
                {t('Every Frontier Model.')}
              </span>
            </h1>

            <p className='text-muted-foreground mt-4 max-w-md text-sm leading-relaxed'>
              {t(BRAND_CONFIG.description)}
            </p>

            <div className='mt-7 space-y-4'>
              {highlights.map((item) => {
                const Icon = item.icon
                return (
                  <div key={item.title} className='flex items-start gap-3.5'>
                    <div className='liquid-glass-pill text-primary flex size-9 shrink-0 items-center justify-center rounded-xl'>
                      <Icon className='size-4' />
                    </div>
                    <div className='min-w-0'>
                      <div className='text-sm font-semibold tracking-tight'>
                        {item.title}
                      </div>
                      <div className='text-muted-foreground mt-0.5 text-xs leading-relaxed'>
                        {item.desc}
                      </div>
                    </div>
                  </div>
                )
              })}
            </div>

            <div className='border-border/30 mt-8 flex flex-wrap items-center gap-2 border-t pt-6'>
              {PROVIDER_PILLS.map((provider) => (
                <span
                  key={provider}
                  className='text-muted-foreground rounded-full border border-(--glass-border) bg-(--glass-input-bg) px-3 py-1 font-mono text-[11px] font-medium'
                >
                  {provider}
                </span>
              ))}
            </div>
          </GlassSurface>
        </div>

        {/* Auth form card */}
        <div className='flex w-full justify-center lg:col-span-6'>
          <div className='relative w-full max-w-[460px]'>
            <div
              aria-hidden='true'
              className='from-foreground/8 to-foreground/4 pointer-events-none absolute -inset-3 -z-10 rounded-[36px] bg-gradient-to-br via-transparent opacity-60 blur-2xl dark:opacity-45'
            />
            <GlassSurface variant='chrome' className='rounded-[28px] p-6 sm:p-8'>
              {props.children}
            </GlassSurface>
          </div>
        </div>
      </main>

      <div aria-hidden='true' className='h-4' />
    </div>
  )
}
