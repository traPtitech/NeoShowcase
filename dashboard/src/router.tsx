import { createRouter, intentPreload, type RoutePreloadFunc, type RouteSectionProps } from '@solidjs/router'
import { type Component, lazy } from 'solid-js'
import {
  getApplication,
  getBuild,
  getBuilds,
  getRepository,
  getRepositoryApps,
  getRepositoryCommits,
} from '/@/libs/api'

const loaders: (() => Promise<unknown>)[] = []
const page = (load: () => Promise<{ default: Component<RouteSectionProps> }>) => {
  loaders.push(load)
  return lazy(load)
}

/** Loads the code of all pages once there is nothing better to do, so that going there waits for the data only. */
export const preloadPages = () => {
  const run = () => {
    for (const load of loaders) load().catch(() => {}) // the page itself reports it
  }
  if ('requestIdleCallback' in window) requestIdleCallback(run, { timeout: 5000 })
  else setTimeout(run, 2000)
}

// Preloads only warm the query cache; the route components read the same queries, and report their failures.
const warm = (request: Promise<unknown>) => void request.catch(() => {})

const preloadApplication: RoutePreloadFunc = ({ params }) => {
  if (!params.id) return
  warm(getBuilds(params.id))
  warm(
    getApplication(params.id).then((app) =>
      Promise.all([getRepository(app.repositoryId), getRepositoryCommits([app.commit])]),
    ),
  )
}

const preloadRepository: RoutePreloadFunc = ({ params }) => {
  if (!params.id) return
  warm(getRepository(params.id))
  warm(getRepositoryApps(params.id).then((apps) => getRepositoryCommits(apps.map((app) => app.commit))))
}

const preloadBuild: RoutePreloadFunc = ({ params }) => {
  if (!params.buildID) return
  warm(getBuild(params.buildID).then((build) => getRepositoryCommits([build.commit])))
}

export const Router = createRouter({
  preloadLinks: intentPreload(),
  routes: [
    { path: '/', component: page(() => import('/@/pages/index')) },
    { path: '/apps', component: page(() => import('/@/pages/apps')) },
    { path: '/apps/new', component: page(() => import('/@/pages/apps/new')) },
    {
      path: '/apps/:id',
      component: page(() => import('/@/pages/apps/[id]')),
      preload: preloadApplication,
      children: [
        { path: '/', component: page(() => import('/@/pages/apps/[id]/index')) },
        { path: '/builds', component: page(() => import('/@/pages/apps/[id]/builds')) },
        {
          path: '/builds/:buildID',
          component: page(() => import('/@/pages/apps/[id]/builds/[id]')),
          preload: preloadBuild,
        },
        {
          path: '/settings',
          component: page(() => import('/@/pages/apps/[id]/settings')),
          children: [
            { path: '/', component: page(() => import('/@/pages/apps/[id]/settings/general')) },
            { path: '/build', component: page(() => import('/@/pages/apps/[id]/settings/build')) },
            { path: '/urls', component: page(() => import('/@/pages/apps/[id]/settings/urls')) },
            { path: '/portForwarding', component: page(() => import('/@/pages/apps/[id]/settings/portForwarding')) },
            { path: '/envVars', component: page(() => import('/@/pages/apps/[id]/settings/envVars')) },
            { path: '/owners', component: page(() => import('/@/pages/apps/[id]/settings/owners')) },
          ],
        },
      ],
    },
    { path: '/repos/new', component: page(() => import('/@/pages/repos/new')) },
    {
      path: '/repos/:id',
      component: page(() => import('/@/pages/repos/[id]')),
      preload: preloadRepository,
      children: [
        { path: '/', component: page(() => import('/@/pages/repos/[id]/index')) },
        {
          path: '/settings',
          component: page(() => import('/@/pages/repos/[id]/settings')),
          children: [
            { path: '/', component: page(() => import('/@/pages/repos/[id]/settings/general')) },
            { path: '/authorization', component: page(() => import('/@/pages/repos/[id]/settings/authorization')) },
            { path: '/owners', component: page(() => import('/@/pages/repos/[id]/settings/owners')) },
          ],
        },
      ],
    },
    { path: '/builds', component: page(() => import('/@/pages/builds')) },
    { path: '/settings', component: page(() => import('/@/pages/settings')) },
    { path: '*404', component: page(() => import('/@/pages/[...404]')) },
  ],
})

export const { paths } = Router
