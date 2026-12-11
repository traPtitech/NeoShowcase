import type { Component } from 'solid-js'
import LogoImage from '/@/assets/logo.svg?url'
import SmallLogoImage from '/@/assets/logo_small.svg?url'
import { SectionBoundary } from '/@/components/layouts/SectionBoundary'
import { me } from '/@/libs/session'
import { Bone, BoneText } from '../UI/Bone'
import { Button } from '../UI/Button'
import { Indicator, useIndicatedLink } from '../UI/Indicator'
import { UserMenuButton } from '../UI/UserMenuButton'
import MobileNavigation from './MobileNavigation'

const UserMenuSkeleton = () => (
  <div class="flex h-11 items-center gap-2 px-2">
    <Bone class="size-8 rounded-full" />
    <BoneText class="text-bold w-24 max-md:hidden" />
    <div class="size-6" />
  </div>
)

export const Header: Component = () => {
  const apps = useIndicatedLink(() => '/apps')
  const builds = useIndicatedLink(() => '/builds')

  return (
    <div class="border-ui-border flex h-16 w-full shrink-0 items-center justify-start gap-3 border-b px-6 py-2.5">
      <div class="flex items-center md:hidden">
        <MobileNavigation />
      </div>
      <a href="/" class="shrink-0">
        {/* 画面幅が768px以下の時はSmallLogoImageを表示する */}
        <picture>
          <source srcset={SmallLogoImage} media="(max-width: 768px)" />
          <img src={LogoImage} alt="NeoShowcase logo" height="28" class="h-7 max-md:w-7 md:w-52" />
        </picture>
      </a>
      <div class="indicator-group flex items-center gap-2 max-md:hidden">
        <Indicator class="bg-transparency-primary-selected rounded-lg" />
        <a href="/apps">
          <Button
            size="medium"
            variants="text"
            active={apps.selected()}
            data-indicated={apps.indicated()}
            tabindex={-1}
          >
            Apps
          </Button>
        </a>
        <a href="/builds">
          <Button
            size="medium"
            variants="text"
            active={builds.selected()}
            data-indicated={builds.indicated()}
            tabindex={-1}
          >
            Queue
          </Button>
        </a>
      </div>
      <div class="ml-auto min-w-0">
        <SectionBoundary title="User Info" variant="compact" skeleton={<UserMenuSkeleton />}>
          <UserMenuButton user={me()} />
        </SectionBoundary>
      </div>
    </div>
  )
}
