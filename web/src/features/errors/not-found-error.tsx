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
import { useNavigate, useRouter } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { GlassSurface } from '@/components/liquid-glass'
import { Button } from '@/components/ui/button'

export function NotFoundError() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { history } = useRouter()
  return (
    <div className='flex min-h-svh items-center justify-center px-4 py-12'>
      <GlassSurface
        variant='chrome'
        className='flex w-full max-w-md flex-col items-center gap-3 rounded-[28px] px-6 py-10 text-center sm:px-10 sm:py-12'
      >
        <h1 className='font-mono text-[5.5rem] leading-none font-bold tracking-tight tabular-nums'>
          404
        </h1>
        <span className='text-lg font-semibold'>
          {t('Oops! Page Not Found!')}
        </span>
        <p className='text-muted-foreground text-sm leading-relaxed'>
          {t("It seems like the page you're looking for")} <br />
          {t('does not exist or might have been removed.')}
        </p>
        <div className='mt-5 flex flex-wrap justify-center gap-3'>
          <Button
            variant='outline'
            className='rounded-full px-5'
            onClick={() => history.go(-1)}
          >
            {t('Go Back')}
          </Button>
          <Button
            className='rounded-full px-5'
            onClick={() => navigate({ to: '/' })}
          >
            {t('Back to Home')}
          </Button>
        </div>
      </GlassSurface>
    </div>
  )
}
