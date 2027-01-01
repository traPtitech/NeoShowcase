import { readFile, stat } from 'node:fs/promises'
import { createServer, type IncomingMessage, request, type ServerResponse } from 'node:http'
import type { AddressInfo } from 'node:net'
import path from 'node:path'
import { buffer } from 'node:stream/consumers'
import { APIService } from '/@/api/neoshowcase/protobuf/gateway_pb'

const distDir = path.resolve(import.meta.dirname, '../../dist')
const apiPrefix = '/neoshowcase.protobuf.APIService/'

const contentTypes: Record<string, string> = {
  '.css': 'text/css',
  '.html': 'text/html; charset=utf-8',
  '.ico': 'image/x-icon',
  '.js': 'text/javascript',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
}

export type Method = keyof (typeof APIService)['method']

/**
 * Serves the built dashboard and, on the same origin, the API: the part of the proxies in production.
 * It sees every request that the browser makes, and can make them fail or wait.
 */
export class Front {
  readonly #api: string
  readonly #server = createServer((req, res) => void this.#serve(req, res))
  readonly #requests: { method: Method; message: Record<string, unknown> }[] = []
  readonly #failing = new Set<Method>()
  readonly #gates = new Map<Method, Promise<void>>()
  readonly #streams = new Map<ServerResponse, Method>()

  constructor(api: string) {
    this.#api = api
  }

  listen = (): Promise<void> => new Promise((resolve) => this.#server.listen(0, '127.0.0.1', resolve))

  get url(): string {
    return `http://127.0.0.1:${(this.#server.address() as AddressInfo).port}`
  }

  close = async (): Promise<void> => {
    const closed = new Promise((resolve) => this.#server.close(resolve))
    this.#server.closeAllConnections() // log streams stay open otherwise
    await closed
  }

  /** The requests that the browsers made to a method so far. */
  requestsTo = (method: Method): Record<string, unknown>[] =>
    this.#requests.filter((r) => r.method === method).map((r) => r.message)

  /** Every method that was called. */
  calledMethods = (): Method[] => [...new Set(this.#requests.map((r) => r.method))]

  /** Makes requests to the methods fail ("backend is down") until `recover` is called. */
  fail = (...methods: Method[]): void => {
    for (const method of methods) this.#failing.add(method)
  }
  recover = (...methods: Method[]): void => {
    for (const method of methods) this.#failing.delete(method)
  }

  /** Holds back requests to `method` until the returned function is called. */
  hold = (method: Method): (() => void) => {
    const { promise, resolve } = Promise.withResolvers<void>()
    this.#gates.set(method, promise)
    return () => {
      this.#gates.delete(method)
      resolve()
    }
  }

  /** Breaks the connections over which `method` is answering. */
  breakConnections = (method: Method): void => {
    for (const [res, m] of this.#streams) if (m === method) res.destroy()
  }

  #serve = async (req: IncomingMessage, res: ServerResponse): Promise<void> => {
    try {
      const url = new URL(req.url ?? '/', this.url)
      await (url.pathname.startsWith(apiPrefix) ? this.#serveApi(url, req, res) : serveDist(url.pathname, res))
    } catch (e) {
      console.error(e)
      if (!res.headersSent) res.writeHead(500)
      res.end()
    }
  }

  #serveApi = async (url: URL, req: IncomingMessage, res: ServerResponse): Promise<void> => {
    const rpc = APIService.methods.find(({ name }) => url.pathname === apiPrefix + name)
    if (!rpc) {
      res.writeHead(404).end()
      return
    }
    const method = rpc.localName as Method
    const body = await buffer(req)
    this.#requests.push({ method, message: messageOf(url, req, body) })
    await this.#gates.get(method)
    if (this.#failing.has(method)) {
      res.writeHead(503, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ code: 'unavailable', message: 'backend is down' }))
      return
    }

    const upstream = request(this.#api + apiPrefix + rpc.name + url.search, {
      method: req.method,
      headers: req.headers,
    })
    upstream.on('response', (response) => {
      this.#streams.set(res, method)
      res.writeHead(response.statusCode ?? 502, response.headers)
      response.on('error', () => res.destroy())
      response.pipe(res)
    })
    upstream.on('error', () => res.destroy())
    res.on('close', () => {
      this.#streams.delete(res)
      upstream.destroy() // the browser stopped reading a log
    })
    upstream.end(body)
  }
}

/** The message of a unary request, which the dashboard sends as JSON. */
const messageOf = (url: URL, req: IncomingMessage, body: Buffer): Record<string, unknown> => {
  const json = req.method === 'GET' ? url.searchParams.get('message') : body.toString()
  return json && (req.method === 'GET' || req.headers['content-type'] === 'application/json') ? JSON.parse(json) : {}
}

const serveDist = async (pathname: string, res: ServerResponse): Promise<void> => {
  const file = await resolveFile(pathname)
  const content = await readFile(file).catch(() => {
    throw new Error('Run "pnpm build" first.')
  })
  res.writeHead(200, { 'Content-Type': contentTypes[path.extname(file)] ?? 'application/octet-stream' })
  res.end(content)
}

/** The file to serve for a path; unknown paths get index.html, like in production (Caddyfile). */
const resolveFile = async (pathname: string): Promise<string> => {
  const file = path.join(distDir, path.normalize(decodeURIComponent(pathname)))
  const isFile = file.startsWith(distDir) && (await stat(file).catch(() => undefined))?.isFile()
  return isFile ? file : path.join(distDir, 'index.html')
}
