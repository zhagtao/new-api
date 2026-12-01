import { useId } from 'react'

import { BRAND_CONFIG, isDefaultBrandLogo } from '@/config/brand'
import { cn } from '@/lib/utils'

export interface BrandMarkProps {
  /** Custom logo URL from backend config; falls back to vector Prism mark when default/empty */
  src?: string | null
  alt?: string
  className?: string
}

/**
 * Vector brand mark with automatic custom-logo fallback.
 * Uses unique gradient IDs per instance so multiple marks on the same page never collide.
 */
export function BrandMark(props: BrandMarkProps) {
  const uid = useId().replaceAll(':', '')

  if (props.src && !isDefaultBrandLogo(props.src)) {
    return (
      <img
        src={props.src}
        alt={props.alt ?? BRAND_CONFIG.name}
        className={cn('size-full rounded-lg object-cover', props.className)}
      />
    )
  }

  return (
    <svg
      viewBox='0 0 64 64'
      fill='none'
      aria-label={props.alt ?? BRAND_CONFIG.name}
      className={cn('size-full shrink-0', props.className)}
    >
      <defs>
        <linearGradient
          id={`${uid}-bg`}
          x1='8'
          y1='6'
          x2='56'
          y2='58'
          gradientUnits='userSpaceOnUse'
        >
          <stop offset='0%' stopColor='#38BDF8' />
          <stop offset='52%' stopColor='#6366F1' />
          <stop offset='100%' stopColor='#8B5CF6' />
        </linearGradient>
        <linearGradient
          id={`${uid}-fl`}
          x1='32'
          y1='14'
          x2='18'
          y2='47'
          gradientUnits='userSpaceOnUse'
        >
          <stop offset='0%' stopColor='#FFFFFF' stopOpacity='0.98' />
          <stop offset='100%' stopColor='#E0F2FE' stopOpacity='0.72' />
        </linearGradient>
        <linearGradient
          id={`${uid}-fr`}
          x1='32'
          y1='14'
          x2='48'
          y2='47'
          gradientUnits='userSpaceOnUse'
        >
          <stop offset='0%' stopColor='#FFFFFF' stopOpacity='0.78' />
          <stop offset='100%' stopColor='#C7D2FE' stopOpacity='0.42' />
        </linearGradient>
        <linearGradient
          id={`${uid}-sh`}
          x1='16'
          y1='8'
          x2='44'
          y2='34'
          gradientUnits='userSpaceOnUse'
        >
          <stop offset='0%' stopColor='#FFFFFF' stopOpacity='0.38' />
          <stop offset='100%' stopColor='#FFFFFF' stopOpacity='0' />
        </linearGradient>
      </defs>
      <rect x='4' y='4' width='56' height='56' rx='16' fill={`url(#${uid}-bg)`} />
      <rect
        x='4.75'
        y='4.75'
        width='54.5'
        height='54.5'
        rx='15.25'
        stroke='#FFFFFF'
        strokeOpacity='0.32'
        strokeWidth='1.5'
      />
      <path
        d='M12 10C16 7 48 7 52 10C54 14 48 26 32 30C16 26 10 14 12 10Z'
        fill={`url(#${uid}-sh)`}
      />
      <polygon points='32,14 16.5,45.5 32,39.5' fill={`url(#${uid}-fl)`} />
      <polygon points='32,14 47.5,45.5 32,39.5' fill={`url(#${uid}-fr)`} />
      <polygon
        points='16.5,45.5 32,39.5 47.5,45.5 32,50'
        fill='#FFFFFF'
        fillOpacity='0.92'
      />
    </svg>
  )
}
