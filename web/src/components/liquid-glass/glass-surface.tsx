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
import * as React from 'react'

import { cn } from '@/lib/utils'

export type GlassSurfaceVariant =
  | 'chrome'
  | 'stage'
  | 'card'
  | 'pill'
  | 'overlay'

export type GlassSurfaceProps = React.ComponentProps<'div'> & {
  variant?: GlassSurfaceVariant
  interactive?: boolean
}

const VARIANT_CLASSES: Record<GlassSurfaceVariant, string> = {
  chrome: 'liquid-glass-chrome rounded-2xl',
  stage: 'liquid-glass-stage rounded-[24px]',
  card: 'liquid-glass-card rounded-2xl',
  pill: 'liquid-glass-pill rounded-full',
  overlay: 'liquid-glass-overlay rounded-2xl',
}

/**
 * Reusable Liquid Glass optical container primitive.
 * When `interactive` is enabled, updates pointer CSS variables directly on the
 * DOM node to render a subtle specular sheen without triggering React re-renders.
 */
export function GlassSurface(props: GlassSurfaceProps) {
  const {
    variant = 'card',
    interactive = false,
    className,
    onPointerMove,
    onPointerLeave,
    ...rest
  } = props

  const handlePointerMove = React.useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (interactive && event.pointerType === 'mouse') {
        const target = event.currentTarget
        const rect = target.getBoundingClientRect()
        const x = ((event.clientX - rect.left) / Math.max(rect.width, 1)) * 100
        const y = ((event.clientY - rect.top) / Math.max(rect.height, 1)) * 100
        target.style.setProperty('--glass-pointer-x', `${x.toFixed(1)}%`)
        target.style.setProperty('--glass-pointer-y', `${y.toFixed(1)}%`)
      }
      onPointerMove?.(event)
    },
    [interactive, onPointerMove]
  )

  const handlePointerLeave = React.useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (interactive) {
        event.currentTarget.style.removeProperty('--glass-pointer-x')
        event.currentTarget.style.removeProperty('--glass-pointer-y')
      }
      onPointerLeave?.(event)
    },
    [interactive, onPointerLeave]
  )

  return (
    <div
      data-slot='glass-surface'
      data-glass-variant={variant}
      onPointerMove={handlePointerMove}
      onPointerLeave={handlePointerLeave}
      className={cn(
        VARIANT_CLASSES[variant],
        interactive &&
          'liquid-specular-sheen transition-[transform,background-color,border-color,box-shadow] duration-200 hover:-translate-y-0.5',
        className
      )}
      {...rest}
    />
  )
}
