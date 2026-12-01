import { Activity, GitBranch, KeyRound, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { GlassSurface } from '@/components/liquid-glass'
import { cn } from '@/lib/utils'

interface FeaturesProps {
  className?: string
}

export function Features(props: FeaturesProps) {
  const { t } = useTranslation()

  const cards = [
    {
      id: 'protocol',
      span: 'lg:col-span-7',
      icon: GitBranch,
      eyebrow: t('Protocol Layer'),
      title: t('Unified Multi-Protocol Translation'),
      desc: t(
        'Speak OpenAI, Anthropic Messages, or Gemini native formats on the edge while routing transparently to any configured upstream.'
      ),
      visual: (
        <div className='mt-5 grid grid-cols-3 gap-2'>
          {[
            { label: '/v1/chat/completions', tag: 'OpenAI' },
            { label: '/v1/messages', tag: 'Anthropic' },
            { label: '/v1beta/models', tag: 'Gemini' },
          ].map((route) => (
            <div
              key={route.label}
              className='rounded-2xl border border-(--glass-border) bg-(--glass-input-bg) px-3 py-2.5'
            >
              <div className='text-primary text-[10px] font-semibold tracking-wider uppercase'>
                {route.tag}
              </div>
              <div className='text-foreground/85 mt-1 truncate font-mono text-[11px]'>
                {route.label}
              </div>
            </div>
          ))}
        </div>
      ),
    },
    {
      id: 'routing',
      span: 'lg:col-span-5',
      icon: Activity,
      eyebrow: t('Reliability'),
      title: t('Weighted Routing & Failover'),
      desc: t(
        'Distribute traffic by priority and weight with automatic retry across healthy upstream channels.'
      ),
      visual: (
        <div className='mt-5 space-y-2'>
          {[
            { channel: 'Primary Cluster', status: 'Healthy', latency: '42ms' },
            { channel: 'Secondary Fallback', status: 'Standby', latency: '68ms' },
          ].map((node) => (
            <div
              key={node.channel}
              className='flex items-center justify-between rounded-2xl border border-(--glass-border) bg-(--glass-input-bg) px-3.5 py-2 text-xs'
            >
              <span className='flex items-center gap-2 font-medium'>
                <span className='size-2 rounded-full bg-emerald-500' />
                {node.channel}
              </span>
              <span className='text-muted-foreground font-mono text-[11px] tabular-nums'>
                {node.latency}
              </span>
            </div>
          ))}
        </div>
      ),
    },
    {
      id: 'observability',
      span: 'lg:col-span-5',
      icon: ShieldCheck,
      eyebrow: t('Observability'),
      title: t('Real-Time Token & Cost Ledger'),
      desc: t(
        'Inspect every request with prompt/completion token counts, model pricing breakdowns, and per-user spend analytics.'
      ),
      visual: (
        <div className='mt-5 grid grid-cols-3 gap-2'>
          {[
            { label: t('Input'), value: '12.4K' },
            { label: t('Output'), value: '3.8K' },
            { label: t('Cost'), value: '$0.084' },
          ].map((metric) => (
            <div
              key={metric.label}
              className='rounded-2xl border border-(--glass-border) bg-(--glass-input-bg) px-3 py-2.5 text-center'
            >
              <div className='text-muted-foreground text-[10px] font-medium'>
                {metric.label}
              </div>
              <div className='mt-1 font-mono text-sm font-semibold tabular-nums'>
                {metric.value}
              </div>
            </div>
          ))}
        </div>
      ),
    },
    {
      id: 'governance',
      span: 'lg:col-span-7',
      icon: KeyRound,
      eyebrow: t('Governance'),
      title: t('Enterprise API Key Control'),
      desc: t(
        'Issue scoped keys with hard quota caps, model allowlists, expiration windows, and IP restrictions for every team or app.'
      ),
      visual: (
        <div className='mt-5 flex flex-wrap gap-2'>
          {[
            t('Model Allowlist'),
            t('Quota Caps'),
            t('Group Routing'),
            t('IP Restriction'),
            t('Expiry Policy'),
            t('Rate Limiting'),
          ].map((policy) => (
            <span
              key={policy}
              className='liquid-glass-pill text-foreground/85 rounded-full px-3 py-1.5 text-xs font-medium'
            >
              {policy}
            </span>
          ))}
        </div>
      ),
    },
  ]

  return (
    <section
      className={cn(
        'relative z-10 px-4 py-14 sm:px-6 md:py-20',
        props.className
      )}
    >
      <div className='mx-auto max-w-6xl'>
        <AnimateInView className='mb-10 text-center md:mb-12'>
          <p className='text-muted-foreground mb-2.5 text-xs font-semibold tracking-[0.16em] uppercase'>
            {t('Core Architecture')}
          </p>
          <h2 className='text-2xl font-bold tracking-[-0.025em] md:text-3xl'>
            {t('Engineered for production AI traffic')}
          </h2>
        </AnimateInView>

        <div className='grid grid-cols-1 gap-5 lg:grid-cols-12'>
          {cards.map((card, index) => {
            const Icon = card.icon
            return (
              <AnimateInView
                key={card.id}
                delay={index * 80}
                animation='fade-up'
                className={card.span}
              >
                <GlassSurface
                  variant='card'
                  interactive
                  className='flex h-full flex-col justify-between rounded-[28px] p-6 sm:p-7'
                >
                  <div>
                    <div className='mb-4 flex items-center gap-2.5'>
                      <div className='liquid-glass-pill text-primary flex size-9 items-center justify-center rounded-xl'>
                        <Icon className='size-4' />
                      </div>
                      <span className='text-muted-foreground text-[11px] font-semibold tracking-[0.12em] uppercase'>
                        {card.eyebrow}
                      </span>
                    </div>
                    <h3 className='text-lg font-semibold tracking-tight'>
                      {card.title}
                    </h3>
                    <p className='text-muted-foreground mt-2 text-sm leading-relaxed'>
                      {card.desc}
                    </p>
                  </div>
                  {card.visual}
                </GlassSurface>
              </AnimateInView>
            )
          })}
        </div>
      </div>
    </section>
  )
}
