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
import { cva, type VariantProps } from 'class-variance-authority'
import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

const iconBadgeVariants = cva(
  'flex shrink-0 items-center justify-center border border-(--glass-border) shadow-[inset_0_1px_0_oklch(1_0_0/30%)] dark:shadow-[inset_0_1px_0_oklch(1_0_0/12%)] [&>svg]:shrink-0',
  {
    variants: {
      tone: {
        neutral: 'bg-(--glass-pill-bg) text-muted-foreground',
        primary: 'border-primary/20 bg-primary/12 text-primary',
        success: 'border-success/20 bg-success/12 text-success',
        warning: 'border-warning/20 bg-warning/12 text-warning',
        info: 'border-info/20 bg-info/12 text-info',
        destructive: 'border-destructive/20 bg-destructive/12 text-destructive',
        'chart-1': 'border-chart-1/20 bg-chart-1/12 text-chart-1',
        'chart-2': 'border-chart-2/20 bg-chart-2/12 text-chart-2',
        'chart-3': 'border-chart-3/20 bg-chart-3/12 text-chart-3',
        'chart-4': 'border-chart-4/20 bg-chart-4/12 text-chart-4',
        'chart-5': 'border-chart-5/20 bg-chart-5/12 text-chart-5',
      },
      size: {
        xs: 'size-5 rounded-md [&>svg]:size-3',
        sm: 'size-7 rounded-lg [&>svg]:size-3.5',
        md: 'size-8 rounded-xl [&>svg]:size-4',
        title: 'size-8 rounded-xl sm:size-9 [&>svg]:size-4',
        lg: 'size-10 rounded-2xl [&>svg]:size-5',
        stat: 'size-5 rounded-md sm:size-7 sm:rounded-lg [&>svg]:size-3 sm:[&>svg]:size-3.5',
      },
    },
    defaultVariants: {
      tone: 'neutral',
      size: 'md',
    },
  }
)

export type IconBadgeTone = NonNullable<
  VariantProps<typeof iconBadgeVariants>['tone']
>

export type IconBadgeSize = NonNullable<
  VariantProps<typeof iconBadgeVariants>['size']
>

interface IconBadgeProps {
  children?: ReactNode
  tone?: IconBadgeTone
  size?: IconBadgeSize
  className?: string
  decorative?: boolean
}

export function IconBadge(props: IconBadgeProps) {
  return (
    <span
      className={cn(
        iconBadgeVariants({ tone: props.tone, size: props.size }),
        props.className
      )}
      aria-hidden={props.decorative ?? true}
    >
      {props.children}
    </span>
  )
}
