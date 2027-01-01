import { spawn } from 'node:child_process'
import path from 'node:path'
import { createInterface } from 'node:readline'

export const repositoryRoot = path.resolve(import.meta.dirname, '../../..')
export const binary = path.resolve(import.meta.dirname, '../.bin/ns-e2e')

export type NeoShowcase = {
  /** URL of the API (the gateway). */
  api: string
  /** URL at which the fakes of everything outside are operated (see `outside.ts`). */
  control: string
  log: () => string
  stop: () => Promise<void>
}

/**
 * Starts the actual gateway and controller, on a database of their own (cmd/e2e.go).
 *
 * `slot`: a number that no other running instance has. The ports are below those that the OS hands out by itself, which
 * could be taken in the meantime.
 */
export const startNeoShowcase = async (slot: number): Promise<NeoShowcase> => {
  const ns = spawn(
    binary,
    ['e2e', '--port', String(20_000 + slot * 10), '--schema', path.join(repositoryRoot, 'migrations/schema.sql')],
    {
      env: { NS_DB_HOST: 'localhost', NS_DB_PORT: '5004', ...process.env },
    },
  )
  let log = ''
  ns.stderr.on('data', (data) => {
    log += data
  })
  const exited = new Promise<void>((resolve) => ns.once('exit', () => resolve()))
  const urls = await new Promise<{ api: string; control: string }>((resolve, reject) => {
    ns.once('error', reject)
    ns.once('exit', () => reject(new Error(`NeoShowcase did not start:\n${log}`)))
    createInterface(ns.stdout).on('line', (line) => {
      if (line.startsWith('{')) resolve(JSON.parse(line))
      else log += `${line}\n`
    })
  })
  return {
    ...urls,
    log: () => log,
    stop: async () => {
      ns.stdin.end() // it quits, and cleans up after itself
      const timer = setTimeout(() => ns.kill('SIGKILL'), 5000)
      await exited
      clearTimeout(timer)
    },
  }
}
