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
import { useThemeCustomization } from '@/context/theme-customization-provider'

/**
 * Global ambient canvas rendered behind the entire spatial floating workbench.
 * Drives soft OKLCH prism orbs whose palette follows `[data-glass-ambient]`
 * and gracefully quiets down in `minimal` mode or `prefers-reduced-motion`.
 */
export function AmbientBackdrop() {
  const { customization } = useThemeCustomization()
  const isMinimal = customization.glassAmbient === 'minimal'

  return (
    <div
      aria-hidden='true'
      data-slot='ambient-backdrop'
      className='pointer-events-none fixed inset-0 -z-10 overflow-hidden transition-colors duration-500'
      style={{ backgroundColor: 'var(--glass-canvas-bg)' }}
    >
      {!isMinimal && (
        <>
          <div
            className='liquid-ambient-orb-a absolute -top-[20%] -left-[12%] h-[68vmax] w-[68vmax] rounded-full opacity-90 blur-[110px]'
            style={{
              background:
                'radial-gradient(circle at center, var(--glass-orb-1) 0%, transparent 70%)',
            }}
          />
          <div
            className='liquid-ambient-orb-b absolute top-[12%] -right-[14%] h-[62vmax] w-[62vmax] rounded-full opacity-85 blur-[120px]'
            style={{
              background:
                'radial-gradient(circle at center, var(--glass-orb-2) 0%, transparent 70%)',
            }}
          />
          <div
            className='liquid-ambient-orb-a absolute -bottom-[24%] left-[22%] h-[58vmax] w-[58vmax] rounded-full opacity-80 blur-[130px]'
            style={{
              animationDelay: '-9s',
              background:
                'radial-gradient(circle at center, var(--glass-orb-3) 0%, transparent 72%)',
            }}
          />
        </>
      )}

      {/* Subtle top atmospheric sheen */}
      <div
        className='absolute inset-0 opacity-45 dark:opacity-25'
        style={{
          background:
            'radial-gradient(ellipse 80% 45% at 50% -10%, oklch(1 0 0 / 50%) 0%, transparent 65%)',
        }}
      />
    </div>
  )
}
