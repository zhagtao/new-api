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
import { BrandMark } from '@/components/brand-mark'
import { isDefaultBrandLogo } from '@/config/brand'
import { cn } from '@/lib/utils'

interface HeaderLogoProps {
  src: string
  alt?: string
  loading: boolean
  logoLoaded: boolean
  className?: string
}

/**
 * Logo component for header with loading state
 * Renders the vector BrandMark immediately for default branding, and fades in custom logos.
 */
export function HeaderLogo(props: HeaderLogoProps) {
  if (isDefaultBrandLogo(props.src)) {
    return (
      <BrandMark
        alt={props.alt ?? 'logo'}
        className={cn('size-7 rounded-lg', props.className)}
      />
    )
  }

  return (
    <img
      src={props.src}
      alt={props.alt ?? 'logo'}
      className={cn(
        'h-6 w-6 rounded-lg transition-opacity duration-200',
        !props.loading && props.logoLoaded ? 'opacity-100' : 'opacity-0',
        props.className
      )}
    />
  )
}
