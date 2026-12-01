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
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import {
  GlassSurface,
  type GlassSurfaceVariant,
} from '@/components/liquid-glass'

describe('GlassSurface', () => {
  it.each<[GlassSurfaceVariant, string]>([
    ['chrome', 'liquid-glass-chrome'],
    ['stage', 'liquid-glass-stage'],
    ['card', 'liquid-glass-card'],
    ['pill', 'liquid-glass-pill'],
    ['overlay', 'liquid-glass-overlay'],
  ])(
    'applies variant=%s optical surface class and data attribute',
    (variant, expectedClass) => {
      render(
        <GlassSurface variant={variant} data-testid='surface'>
          Content
        </GlassSurface>
      )

      const el = screen.getByTestId('surface')
      expect(el).toHaveAttribute('data-glass-variant', variant)
      expect(el).toHaveClass(expectedClass)
    }
  )

  it('forwards aria attributes and custom className', () => {
    render(
      <GlassSurface
        aria-label='Glass panel'
        className='custom-pad'
        role='region'
      >
        Region body
      </GlassSurface>
    )

    const region = screen.getByRole('region', { name: 'Glass panel' })
    expect(region).toHaveClass('liquid-glass-card', 'custom-pad')
  })

  it('tracks pointer specular coordinates on mouse move and clears on leave when interactive', () => {
    render(
      <GlassSurface interactive data-testid='interactive-surface'>
        Interactive
      </GlassSurface>
    )

    const el = screen.getByTestId('interactive-surface')
    expect(el).toHaveClass('liquid-specular-sheen')

    el.getBoundingClientRect = () =>
      ({
        left: 100,
        top: 50,
        width: 200,
        height: 100,
        right: 300,
        bottom: 150,
        x: 100,
        y: 50,
        toJSON: () => ({}),
      }) as DOMRect

    fireEvent.pointerMove(el, {
      clientX: 200,
      clientY: 100,
      pointerType: 'mouse',
    })
    expect(el.style.getPropertyValue('--glass-pointer-x')).toBe('50.0%')
    expect(el.style.getPropertyValue('--glass-pointer-y')).toBe('50.0%')

    fireEvent.pointerLeave(el)
    expect(el.style.getPropertyValue('--glass-pointer-x')).toBe('')
    expect(el.style.getPropertyValue('--glass-pointer-y')).toBe('')
  })
})
