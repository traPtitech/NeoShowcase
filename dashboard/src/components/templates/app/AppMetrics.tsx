import { timestampDate, timestampNow } from '@bufbuild/protobuf/wkt'
import {
  CategoryScale,
  Chart,
  type ChartData,
  type ChartOptions,
  Colors,
  Filler,
  Legend,
  LinearScale,
  LineController,
  LineElement,
  PointElement,
  Title,
  Tooltip,
} from 'chart.js'
import { type Component, createEffect, createMemo, onSettled, Show } from 'solid-js'
import type { ApplicationMetric } from '/@/api/neoshowcase/protobuf/gateway_pb'
import PendingContainer from '/@/components/layouts/PendingContainer'
import { StaleNotice } from '/@/components/templates/StaleNotice'
import { client } from '/@/libs/api'
import { formatBytes, formatPercent } from '/@/libs/format'
import { createDeferredFetch } from '/@/libs/liveQuery'

Chart.register(
  LineController,
  LineElement,
  PointElement,
  CategoryScale,
  LinearScale,
  Filler,
  Tooltip,
  Legend,
  Colors,
  Title,
)

export interface AppMetricsOptions {
  min: number
  max: number
  yLabel: (v: number) => string
}

const knownMetricsOptions: Record<string, Partial<AppMetricsOptions>> = {
  CPU: { min: 0, max: 1, yLabel: formatPercent },
  Memory: { min: 0, yLabel: formatBytes },
}

export interface AppMetricsProps extends Partial<AppMetricsOptions> {
  appID: string
  metricsName: string
}

const refreshIntervalMs = 60000

export const AppMetrics: Component<AppMetricsProps> = (props) => {
  // Explicitly given options win over the known defaults for this metric.
  const option = <K extends keyof AppMetricsOptions>(name: string, key: K): AppMetricsOptions[K] | undefined =>
    props[key] ?? knownMetricsOptions[name]?.[key]

  // The props come from query-backed data, and Solid 2 re-runs a computation reading such data whenever a
  // revalidation settles, even with an identical value. Memoized primitives only notify on an actual change,
  // so an unchanged app revalidation does not refetch the metrics ahead of the refresh timer.
  const appID = createMemo(() => props.appID)
  const metricsName = createMemo(() => props.metricsName)
  // Deferred: choosing another metric takes effect at once, and the chart follows when its data is there. Until then
  // it still shows the previous metric, so the name comes with the data. One per app: the chart of an app must not
  // stay under the name of the next.
  const source = createMemo(() => {
    const applicationId = appID()
    return createDeferredFetch<Points>((prev) => {
      const name = metricsName()
      return client
        .getApplicationMetrics({ applicationId, metricsName: name, before: timestampNow(), limitSeconds: 3600n })
        .then(
          (res) => ({ name, points: res.metrics, stale: false }),
          (e) => {
            if (prev?.name !== name) throw e
            return { ...prev, stale: true } // a failed refetch keeps the chart
          },
        )
    })
  })
  const metrics = () => source()()

  // Everything chart.js needs, derived from the latest response.
  const view = createMemo(() => {
    const { name, points } = metrics()
    const values = points.map((m) => m.value)
    const maxValue = Math.max(0, ...values)
    const yLabel = option(name, 'yLabel')
    const max = option(name, 'max')

    const data: ChartData<'line'> = {
      labels: points.map((m) => (m.time ? timestampDate(m.time).toLocaleTimeString() : '')),
      datasets: [{ label: name, data: values }],
    }
    const options: ChartOptions<'line'> = {
      animation: false,
      responsive: true,
      maintainAspectRatio: false,
      elements: { line: { fill: 'origin' } },
      scales: {
        y: {
          min: option(name, 'min'),
          max: max ? Math.min(maxValue * 1.2 || max, max) : maxValue * 1.2,
          ticks: { callback: yLabel ? (v) => yLabel(Number(v)) : undefined },
        },
      },
      plugins: {
        tooltip: {
          callbacks: {
            label: (item) => (yLabel ? `${name}: ${yLabel(item.raw as number)}` : undefined),
          },
        },
      },
    }
    return { data, options }
  })

  onSettled(() => {
    const timer = setInterval(() => source().refetch(), refreshIntervalMs)
    return () => clearInterval(timer)
  })

  return (
    <Show when={view()}>
      {(view) => (
        // Not `isPending(() => metrics())`: reading it here keeps the block out of the document for a moment after the
        // first response, and chart.js needs its canvas in the document.
        <PendingContainer isPending={metrics().name !== metricsName()} class="relative">
          <LineChart view={view()} />
          <div class="absolute inset-x-0 top-0 [&:not(:empty)]:p-2">
            <StaleNotice stale={metrics().stale} onRetry={() => source().refetch()} />
          </div>
        </PendingContainer>
      )}
    </Show>
  )
}

type Points = { name: string; points: ApplicationMetric[]; stale: boolean }

type ChartView = { data: ChartData<'line'>; options: ChartOptions<'line'> }

const LineChart: Component<{ view: ChartView }> = (props) => {
  let canvas!: HTMLCanvasElement
  let chart: Chart<'line'> | undefined
  createEffect(
    () => props.view,
    ({ data, options }) => {
      if (!chart) {
        chart = new Chart(canvas, { type: 'line', data, options })
        return
      }
      chart.data = data
      chart.options = options
      chart.update('none')
    },
  )
  onSettled(() => () => chart?.destroy())

  return <canvas ref={canvas} />
}
