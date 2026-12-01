import { Link } from '@tanstack/react-router'
import { ArrowUpRight, KeyRound, LineChart, PlugZap } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { GlassSurface } from '@/components/liquid-glass'

export function HowItWorks() {
  const { t } = useTranslation()

  const steps = [
    {
      num: '01',
      title: t('Issue an API Key'),
      desc: t(
        'Generate a scoped key with optional quota limits and model allowlists in seconds.'
      ),
      badge: 'sk-••••••••',
      href: '/keys',
      cta: t('Manage Keys'),
      icon: KeyRound,
    },
    {
      num: '02',
      title: t('Connect Your Agent'),
      desc: t(
        'Set the base URL in Claude Code, Codex CLI, Gemini CLI, or your IDE agent—native protocols work out of the box.'
      ),
      badge: 'ANTHROPIC_BASE_URL',
      href: '/models',
      cta: t('Browse Models'),
      icon: PlugZap,
    },
    {
      num: '03',
      title: t('Track Usage & Spend'),
      desc: t(
        'Monitor token throughput, channel latency, and exact cost attribution in real time.'
      ),
      badge: 'Live Ledger',
      href: '/dashboard',
      cta: t('Open Console'),
      icon: LineChart,
    },
  ]

  return (
    <section className='relative z-10 px-4 py-14 sm:px-6 md:py-20'>
      <div className='mx-auto max-w-6xl'>
        <AnimateInView className='mb-10 text-center md:mb-12'>
          <p className='text-muted-foreground mb-2.5 text-xs font-semibold tracking-[0.16em] uppercase'>
            {t('Quick Integration')}
          </p>
          <h2 className='text-2xl font-bold tracking-[-0.025em] md:text-3xl'>
            {t('From key creation to first token in minutes')}
          </h2>
        </AnimateInView>

        <div className='grid gap-5 md:grid-cols-3'>
          {steps.map((step, i) => {
            const Icon = step.icon
            return (
              <AnimateInView
                key={step.num}
                delay={i * 100}
                animation='fade-up'
              >
                <GlassSurface
                  variant='card'
                  interactive
                  className='flex h-full flex-col justify-between rounded-[26px] p-6'
                >
                  <div>
                    <div className='mb-5 flex items-center justify-between'>
                      <div className='liquid-glass-pill text-primary flex size-10 items-center justify-center rounded-2xl'>
                        <Icon className='size-4.5' />
                      </div>
                      <span className='text-muted-foreground/60 font-mono text-xs font-semibold'>
                        {step.num}
                      </span>
                    </div>
                    <h3 className='text-base font-semibold tracking-tight'>
                      {step.title}
                    </h3>
                    <p className='text-muted-foreground mt-2 text-sm leading-relaxed'>
                      {step.desc}
                    </p>
                  </div>

                  <div className='border-border/30 mt-6 flex items-center justify-between border-t pt-4'>
                    <code className='text-muted-foreground rounded-lg border border-(--glass-border) bg-(--glass-input-bg) px-2 py-0.5 font-mono text-[11px]'>
                      {step.badge}
                    </code>
                    <Link
                      to={step.href}
                      className='text-foreground/80 hover:text-primary inline-flex items-center gap-1 text-xs font-medium transition-colors'
                    >
                      {step.cta}
                      <ArrowUpRight className='size-3.5' />
                    </Link>
                  </div>
                </GlassSurface>
              </AnimateInView>
            )
          })}
        </div>
      </div>
    </section>
  )
}
