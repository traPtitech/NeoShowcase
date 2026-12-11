import { execFileSync } from 'node:child_process'
import { binary, repositoryRoot } from './neoshowcase'

/** Builds the backend before the tests are run. */
export default (): void => {
  execFileSync('go', ['build', '-tags', 'e2e', '-o', binary, './cmd'], { cwd: repositoryRoot, stdio: 'inherit' })
}
