import { Link } from '@tanstack/react-router'
import { Fragment } from 'react'
import { useTranslation } from 'react-i18next'

import { BrandMark } from '@/components/brand-mark'
import { BRAND_CONFIG } from '@/config/brand'
import { useStatus } from '@/hooks/use-status'
import { useSystemConfig } from '@/hooks/use-system-config'
import { cn } from '@/lib/utils'

interface FooterLink {
  text: string
  href: string
}

interface FooterProps {
  logo?: string
  name?: string
  links?: FooterLink[]
  copyright?: string
  className?: string
}

function FooterLinkItem(props: { link: FooterLink }) {
  const { t } = useTranslation()
  const isExternal = props.link.href.startsWith('http')
  const label = t(props.link.text)

  if (isExternal) {
    return (
      <a
        href={props.link.href}
        target='_blank'
        rel='noopener noreferrer'
        className='text-muted-foreground hover:text-foreground text-xs font-medium transition-colors duration-200'
      >
        {label}
      </a>
    )
  }

  return (
    <Link
      to={props.link.href}
      className='text-muted-foreground hover:text-foreground text-xs font-medium transition-colors duration-200'
    >
      {label}
    </Link>
  )
}

function LegalLinks(props: { leadingSeparator?: boolean }) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const items: { key: string; label: string; href: string }[] = []
  if (status?.user_agreement_enabled) {
    items.push({
      key: 'user-agreement',
      label: t('User Agreement'),
      href: '/user-agreement',
    })
  }
  if (status?.privacy_policy_enabled) {
    items.push({
      key: 'privacy-policy',
      label: t('Privacy Policy'),
      href: '/privacy-policy',
    })
  }
  if (items.length === 0) {
    return null
  }
  return (
    <>
      {items.map((item, index) => (
        <Fragment key={item.key}>
          {(props.leadingSeparator || index > 0) && (
            <span aria-hidden='true' className='text-muted-foreground/30'>
              ·
            </span>
          )}
          <Link
            to={item.href}
            className='hover:text-foreground transition-colors duration-200'
          >
            {item.label}
          </Link>
        </Fragment>
      ))}
    </>
  )
}

export function Footer(props: FooterProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const { systemName, logo: systemLogo, footerHtml } = useSystemConfig()

  const displayLogo = systemLogo || props.logo || BRAND_CONFIG.logo
  const displayName = systemName || props.name || BRAND_CONFIG.name
  const currentYear = new Date().getFullYear()
  const docsLink = status?.docs_link as string | undefined

  const defaultLinks: FooterLink[] = [
    { text: 'Models', href: '/models' },
    { text: 'Pricing', href: '/pricing' },
    ...(docsLink ? [{ text: 'Docs', href: docsLink }] : []),
    { text: 'About', href: '/about' },
  ]
  const navLinks = props.links ?? defaultLinks

  if (footerHtml) {
    return (
      <footer className={cn('relative z-10 pb-8', props.className)}>
        <div className='mx-auto w-full max-w-6xl px-4 py-4 sm:px-6'>
          <div className='liquid-glass-card flex flex-col items-center justify-between gap-4 rounded-3xl px-5 py-4 sm:flex-row sm:px-6'>
            <div
              className='custom-footer text-muted-foreground min-w-0 text-center text-sm sm:text-left'
              dangerouslySetInnerHTML={{ __html: footerHtml }}
            />
            <div className='text-muted-foreground/70 flex w-full flex-wrap items-center justify-center gap-x-3 gap-y-1 text-xs sm:w-auto sm:justify-end'>
              <LegalLinks />
            </div>
          </div>
        </div>
      </footer>
    )
  }

  return (
    <footer
      className={cn('relative z-10 px-4 pt-6 pb-10 sm:px-6', props.className)}
    >
      <div className='liquid-glass-card mx-auto max-w-6xl rounded-[26px] px-6 py-6 sm:px-8'>
        <div className='flex flex-col items-center justify-between gap-5 sm:flex-row'>
          <div className='flex items-center gap-3'>
            <Link to='/' className='flex items-center gap-2.5'>
              <span className='size-7 shrink-0 overflow-hidden rounded-lg'>
                <BrandMark src={displayLogo} alt={displayName} />
              </span>
              <span className='text-sm font-semibold tracking-tight'>
                {displayName}
              </span>
            </Link>
            <span
              aria-hidden='true'
              className='text-muted-foreground/30 hidden sm:inline'
            >
              |
            </span>
            <span className='text-muted-foreground/75 hidden text-xs sm:inline'>
              {t(BRAND_CONFIG.tagline)}
            </span>
          </div>

          <nav
            aria-label={t('Footer navigation')}
            className='flex flex-wrap items-center justify-center gap-x-5 gap-y-2'
          >
            {navLinks.map((link) => (
              <FooterLinkItem key={link.href} link={link} />
            ))}
          </nav>
        </div>

        <div className='border-border/30 text-muted-foreground/60 mt-5 flex flex-col items-center justify-between gap-2 border-t pt-4 text-xs sm:flex-row'>
          <span>
            &copy; {currentYear} {displayName}.{' '}
            {props.copyright ?? t('footer.defaultCopyright')}
          </span>
          <div className='flex flex-wrap items-center gap-x-2 gap-y-1'>
            <LegalLinks />
          </div>
        </div>
      </div>
    </footer>
  )
}
