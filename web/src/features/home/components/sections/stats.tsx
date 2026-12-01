import {
  Anthropic,
  Cohere,
  DeepSeek,
  Gemini,
  Meta,
  Mistral,
  OpenAI,
  Qwen,
} from '@lobehub/icons'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { GlassSurface } from '@/components/liquid-glass'
import { cn } from '@/lib/utils'

interface StatsProps {
  className?: string
}

const PROVIDERS = [
  { name: 'OpenAI', Icon: OpenAI },
  { name: 'Anthropic', Icon: Anthropic },
  { name: 'Gemini', Icon: Gemini },
  { name: 'DeepSeek', Icon: DeepSeek },
  { name: 'Qwen', Icon: Qwen },
  { name: 'Meta Llama', Icon: Meta },
  { name: 'Mistral', Icon: Mistral },
  { name: 'Cohere', Icon: Cohere },
] as const

const CAPABILITIES = [
  'Chat Completions',
  'Reasoning',
  'Vision',
  'Audio',
  'Video',
  'Embeddings',
] as const

export function Stats(props: StatsProps) {
  const { t } = useTranslation()

  return (
    <section className={cn('relative z-10 px-4 py-8 sm:px-6', props.className)}>
      <AnimateInView className='mx-auto max-w-6xl' animation='fade-up'>
        <GlassSurface
          variant='card'
          className='rounded-[28px] px-6 py-7 sm:px-8 sm:py-8'
        >
          <div className='flex flex-col items-center justify-between gap-2 text-center sm:flex-row sm:text-left'>
            <p className='text-muted-foreground text-xs font-semibold tracking-[0.14em] uppercase'>
              {t('Compatible Model Ecosystem')}
            </p>
            <div className='flex flex-wrap items-center justify-center gap-1.5'>
              {CAPABILITIES.map((cap) => (
                <span
                  key={cap}
                  className='text-muted-foreground rounded-full border border-(--glass-border) bg-(--glass-input-bg) px-2.5 py-0.5 font-mono text-[10.5px]'
                >
                  {t(cap)}
                </span>
              ))}
            </div>
          </div>

          <div className='mt-5 grid grid-cols-2 gap-2.5 sm:grid-cols-4 lg:grid-cols-8'>
            {PROVIDERS.map(({ name, Icon }) => (
              <div
                key={name}
                className='liquid-glass-pill flex items-center justify-center gap-2 rounded-2xl px-3 py-2.5 text-xs font-medium text-foreground/85 transition-transform duration-200 hover:-translate-y-0.5'
              >
                <Icon size={16} className='shrink-0' />
                <span className='truncate'>{name}</span>
              </div>
            ))}
          </div>
        </GlassSurface>
      </AnimateInView>
    </section>
  )
}
