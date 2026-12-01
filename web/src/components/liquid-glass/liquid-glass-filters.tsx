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
/**
 * Global hidden SVG filter definitions for subtle edge refraction on hero
 * glass prisms and spotlight capsules. Kept lightweight and strictly isolated
 * from small-text surfaces so typography stays razor-sharp.
 */
export function LiquidGlassFilters() {
  return (
    <svg
      aria-hidden='true'
      className='pointer-events-none fixed size-0 overflow-hidden'
      focusable='false'
    >
      <defs>
        <filter
          id='liquid-glass-refract'
          x='-5%'
          y='-5%'
          width='110%'
          height='110%'
          colorInterpolationFilters='sRGB'
        >
          <feTurbulence
            type='fractalNoise'
            baseFrequency='0.012 0.018'
            numOctaves='2'
            seed='7'
            result='noise'
          />
          <feGaussianBlur in='noise' stdDeviation='1.5' result='softNoise' />
          <feDisplacementMap
            in='SourceGraphic'
            in2='softNoise'
            scale='6'
            xChannelSelector='R'
            yChannelSelector='G'
          />
        </filter>
      </defs>
    </svg>
  )
}
