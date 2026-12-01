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
import { useTranslation } from 'react-i18next'

import { GlassSurface } from '@/components/liquid-glass'
import { Button } from '@/components/ui/button'

export function MaintenanceError() {
  const { t } = useTranslation()
  return (
    <div className='flex min-h-svh items-center justify-center px-4 py-12'>
      <GlassSurface
        variant='chrome'
        className='flex w-full max-w-md flex-col items-center gap-3 rounded-[28px] px-6 py-10 text-center sm:px-10 sm:py-12'
      >
        <h1 className='font-mono text-[5.5rem] leading-none font-bold tracking-tight tabular-nums'>
          503
        </h1>
        <span className='text-lg font-semibold'>
          {t('Website is under maintenance!')}
        </span>
        <p className='text-muted-foreground text-sm leading-relaxed'>
          {t('The site is not available at the moment.')} <br />
          {t("We'll be back online shortly.")}
        </p>
        <div className='mt-5 flex justify-center gap-3'>
          <Button variant='outline' className='rounded-full px-5'>
            {t('Learn more')}
          </Button>
        </div>
      </GlassSurface>
    </div>
  )
}
