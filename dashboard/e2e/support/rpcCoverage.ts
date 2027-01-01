import type { FullResult, Reporter, TestCase, TestResult } from '@playwright/test/reporter'
import { APIService } from '/@/api/neoshowcase/protobuf/gateway_pb'

/** Name of the attachment in which a test reports the API methods it called. */
export const rpcAttachment = 'rpc-methods'

const methods = Object.keys(APIService.method)

/**
 * Methods that no page calls, with the reason. Remove an entry once a page uses it: the reporter insists.
 */
const unused: Record<string, string> = {}

/**
 * Fails a full run in which some API method was never called: a feature that no journey covers (e2e/README.md).
 * Only a plain `playwright test` is judged, as anything else may have selected tests.
 */
export default class RpcCoverage implements Reporter {
  readonly #called = new Set<string>()
  #isFullRun = false

  onBegin(): void {
    // any argument or option selects tests, or may
    const args = process.argv.slice(2).filter((arg) => arg !== 'test')
    this.#isFullRun = args.length === 0
  }

  onTestEnd(_test: TestCase, result: TestResult): void {
    const body = result.attachments.find(({ name }) => name === rpcAttachment)?.body
    if (!body) return
    for (const method of JSON.parse(body.toString()) as string[]) this.#called.add(method)
  }

  async onEnd(result: FullResult): Promise<{ status: 'failed' } | undefined> {
    if (!this.#isFullRun || result.status !== 'passed') return undefined
    const missing = methods.filter((method) => !this.#called.has(method) && !(method in unused))
    const stale = Object.keys(unused).filter((method) => this.#called.has(method))
    if (missing.length > 0) console.error(`API methods that no E2E test calls: ${missing.join(', ')}`)
    if (stale.length > 0) console.error(`No longer unused, remove from rpcCoverage.ts: ${stale.join(', ')}`)
    return missing.length + stale.length > 0 ? { status: 'failed' } : undefined
  }
}
