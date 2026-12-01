import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  BookOpen,
  Bot,
  Sparkles,
  Terminal,
  Zap,
} from 'lucide-react'
import { motion } from 'motion/react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { GlassSurface } from '@/components/liquid-glass'
import { Button } from '@/components/ui/button'
import { BRAND_CONFIG } from '@/config/brand'
import { useStatus } from '@/hooks/use-status'
import { MOTION_TRANSITION } from '@/lib/motion'
import { cn } from '@/lib/utils'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

type AgentTab = 'claude-code' | 'codex' | 'gemini-cli' | 'opencode'

interface AgentPreset {
  id: AgentTab
  label: string
  protocol: string
  endpointSuffix: string
  capabilities: ReadonlyArray<string>
  buildConfig: (cleanBase: string) => string
}

const AGENT_PRESETS: ReadonlyArray<AgentPreset> = [
  {
    id: 'claude-code',
    label: 'Claude Code',
    protocol: 'Anthropic Messages',
    endpointSuffix: '',
    capabilities: ['Tool Use', 'Prompt Caching', 'Extended Thinking'],
    buildConfig: (cleanBase) => `# Configure Claude Code to route through this gateway
export ANTHROPIC_BASE_URL="${cleanBase}"
export ANTHROPIC_AUTH_TOKEN="sk-your-api-key"

# Launch agent in your repository
claude`,
  },
  {
    id: 'codex',
    label: 'Codex CLI',
    protocol: 'OpenAI Responses',
    endpointSuffix: '/v1',
    capabilities: ['Responses API', 'Reasoning Effort', 'Streaming'],
    buildConfig: (cleanBase) => `# ~/.codex/config.toml
model_provider = "gateway"

[model_providers.gateway]
base_url = "${cleanBase}/v1"
env_key = "OPENAI_API_KEY"
wire_api = "responses"

# Run with: OPENAI_API_KEY="sk-your-api-key" codex`,
  },
  {
    id: 'gemini-cli',
    label: 'Gemini CLI',
    protocol: 'Gemini Native',
    endpointSuffix: '',
    capabilities: ['Long Context', 'Function Calling', 'Multimodal'],
    buildConfig: (cleanBase) => `# Point Gemini CLI to the unified gateway
export GOOGLE_GEMINI_BASE_URL="${cleanBase}"
export GEMINI_API_KEY="sk-your-api-key"

# Start an interactive coding session
gemini`,
  },
  {
    id: 'opencode',
    label: 'OpenCode / IDE',
    protocol: 'OpenAI Compatible',
    endpointSuffix: '/v1',
    capabilities: ['Cursor / Cline', 'Multi-Model Routing', 'Auto Failover'],
    buildConfig: (cleanBase) => `// opencode.json / Cline / Cursor custom provider
{
  "provider": {
    "gateway": {
      "baseURL": "${cleanBase}/v1",
      "apiKey": "sk-your-api-key",
      "models": ["claude-sonnet-4-5", "gpt-5", "gemini-2.5-pro"]
    }
  }
}`,
  },
]

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const [activeTab, setActiveTab] = useState<AgentTab>('claude-code')

  const docsUrl =
    (status?.docs_link as string | undefined) || BRAND_CONFIG.docsFallbackRoute

  const baseUrl = useMemo(() => {
    const serverAddr = (status?.server_address as string | undefined)?.trim()
    if (serverAddr) return serverAddr
    if (typeof window !== 'undefined' && window.location.origin) {
      return window.location.origin
    }
    return 'https://api.example.com'
  }, [status?.server_address])

  const cleanBase = baseUrl.replace(/\/+$/, '')

  const activePreset = useMemo(
    () =>
      AGENT_PRESETS.find((preset) => preset.id === activeTab) ??
      AGENT_PRESETS[0],
    [activeTab]
  )

  const codeSnippet = useMemo(
    () => activePreset.buildConfig(cleanBase),
    [activePreset, cleanBase]
  )

  const displayEndpoint = `${cleanBase}${activePreset.endpointSuffix}`

  const renderSecondaryAction = () => {
    const isExternal = docsUrl.startsWith('http')
    if (isExternal) {
      return (
        <Button
          variant='outline'
          className='group inline-flex h-11 items-center gap-1.5 rounded-full px-5 text-sm font-medium active:scale-[0.97]'
          render={
            <a href={docsUrl} target='_blank' rel='noopener noreferrer' />
          }
        >
          <BookOpen className='text-muted-foreground/80 group-hover:text-foreground size-4 transition-colors duration-200' />
          <span>{t('Docs')}</span>
        </Button>
      )
    }
    return (
      <Button
        variant='outline'
        className='group inline-flex h-11 items-center gap-1.5 rounded-full px-5 text-sm font-medium active:scale-[0.97]'
        render={<Link to={docsUrl} />}
      >
        <Sparkles className='text-muted-foreground/80 group-hover:text-foreground size-4 transition-colors duration-200' />
        <span>{t('Explore Models')}</span>
      </Button>
    )
  }

  return (
    <section
      className={cn(
        'relative z-10 overflow-hidden px-4 pt-22 pb-16 sm:px-6 md:pt-28 md:pb-22',
        props.className
      )}
    >
      <div className='mx-auto flex max-w-5xl flex-col items-center text-center'>
        <GlassSurface
          variant='pill'
          className='landing-animate-fade-up text-foreground/85 mb-6 inline-flex items-center gap-2 px-4 py-1.5 text-xs font-medium opacity-0'
          style={{ animationDelay: '0ms' }}
        >
          <span className='relative flex size-2'>
            <span className='absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-500/55 opacity-60' />
            <span className='relative inline-flex size-2 rounded-full bg-emerald-500' />
          </span>
          <span>{t('Built for AI Agents & Coding Workflows')}</span>
        </GlassSurface>

        <h1
          className='landing-animate-fade-up max-w-3xl text-[clamp(2.4rem,5vw,3.9rem)] leading-[1.08] font-bold tracking-[-0.03em] text-balance opacity-0'
          style={{ animationDelay: '60ms' }}
        >
          {t('One Gateway.')}
          <br />
          <span className='text-foreground/50'>
            {t('Power Every AI Agent.')}
          </span>
        </h1>

        <p
          className='landing-animate-fade-up text-muted-foreground mt-5 max-w-2xl text-base leading-relaxed opacity-0 sm:text-[17px]'
          style={{ animationDelay: '120ms' }}
        >
          {t(
            'Drop-in routing for Claude Code, Codex CLI, Gemini CLI, and IDE agents—with native protocol translation, prompt caching, and live cost control.'
          )}
        </p>

        <div
          className='landing-animate-fade-up mt-8 flex flex-wrap items-center justify-center gap-3 opacity-0'
          style={{ animationDelay: '180ms' }}
        >
          {props.isAuthenticated ? (
            <>
              <Button
                className='group h-11 rounded-full px-6 text-sm font-medium active:scale-[0.97]'
                render={<Link to='/dashboard' />}
              >
                {t('Go to Dashboard')}
                <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
              </Button>
              {renderSecondaryAction()}
            </>
          ) : (
            <>
              <Button
                className='group h-11 rounded-full px-6 text-sm font-medium active:scale-[0.97]'
                render={<Link to='/sign-up' />}
              >
                {t('Get Started')}
                <ArrowRight className='ml-1.5 size-4 transition-transform duration-200 group-hover:translate-x-0.5' />
              </Button>
              <Button
                variant='outline'
                className='h-11 rounded-full px-5 text-sm font-medium active:scale-[0.97]'
                render={<Link to='/pricing' />}
              >
                {t('View Pricing')}
              </Button>
              {renderSecondaryAction()}
            </>
          )}
        </div>

        {/* Interactive Agent Quick-Connect Deck */}
        <div
          className='landing-animate-fade-up mt-12 w-full max-w-3xl text-left opacity-0'
          style={{ animationDelay: '240ms' }}
        >
          <GlassSurface
            variant='chrome'
            className='overflow-hidden rounded-[26px] p-1.5'
          >
            {/* Agent Selector Bar */}
            <div className='flex flex-wrap items-center justify-between gap-2 px-3 py-2'>
              <div className='flex flex-wrap items-center gap-1 rounded-full border border-(--glass-border) bg-(--glass-input-bg) p-1'>
                {AGENT_PRESETS.map((preset) => {
                  const isActive = activeTab === preset.id
                  return (
                    <button
                      key={preset.id}
                      type='button'
                      onClick={() => setActiveTab(preset.id)}
                      className={cn(
                        'relative rounded-full px-3.5 py-1 text-xs font-medium transition-colors',
                        isActive
                          ? 'text-foreground'
                          : 'text-muted-foreground hover:text-foreground'
                      )}
                    >
                      {isActive && (
                        <motion.span
                          layoutId='hero-agent-pill'
                          transition={MOTION_TRANSITION.liquidPill}
                          className='liquid-glass-pill absolute inset-0 rounded-full'
                        />
                      )}
                      <span className='relative z-10'>{preset.label}</span>
                    </button>
                  )
                })}
              </div>

              <div className='flex items-center gap-2'>
                <span className='text-muted-foreground hidden items-center gap-1.5 rounded-full border border-(--glass-border) bg-(--glass-input-bg) px-2.5 py-1 font-mono text-[11px] sm:inline-flex'>
                  <Bot className='text-primary size-3.5' />
                  {activePreset.protocol}
                </span>
                <CopyButton
                  value={codeSnippet}
                  variant='ghost'
                  size='sm'
                  className='h-7 rounded-full px-2.5 text-xs'
                  tooltip={t('Copy agent config')}
                />
              </div>
            </div>

            {/* Config Viewport */}
            <div className='rounded-[20px] border border-(--glass-border) bg-(--glass-input-bg) px-5 py-4'>
              <pre className='text-foreground/90 overflow-x-auto font-mono text-[12.5px] leading-relaxed'>
                <code>{codeSnippet}</code>
              </pre>

              {/* Agent Capabilities & Live Endpoint Bar */}
              <div className='border-border/30 mt-4 flex flex-wrap items-center justify-between gap-2 border-t pt-3'>
                <div className='flex flex-wrap items-center gap-1.5'>
                  {activePreset.capabilities.map((cap) => (
                    <span
                      key={cap}
                      className='text-muted-foreground inline-flex items-center gap-1 rounded-full border border-(--glass-border) bg-background/40 px-2.5 py-0.5 text-[11px] font-medium'
                    >
                      <Zap className='text-primary/80 size-3' />
                      {t(cap)}
                    </span>
                  ))}
                </div>
                <div className='text-muted-foreground inline-flex items-center gap-1.5 font-mono text-[11px]'>
                  <Terminal className='size-3.5' />
                  <span className='max-w-56 truncate'>{displayEndpoint}</span>
                </div>
              </div>
            </div>
          </GlassSurface>
        </div>
      </div>
    </section>
  )
}
