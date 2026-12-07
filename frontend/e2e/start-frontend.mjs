import { spawn } from 'node:child_process'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const frontendDir = path.resolve(__dirname, '..')
const npmCmd = process.platform === 'win32' ? 'npm.cmd' : 'npm'

const child = spawn(npmCmd, ['run', 'dev', '--', '--port', '3001', '--host', '127.0.0.1'], {
  cwd: frontendDir,
  env: {
    ...process.env,
    NUXT_PUBLIC_API_BASE: 'http://127.0.0.1:8082'
  },
  stdio: 'inherit',
  // No Windows, o Node >= 18.20.2 recusa executar .cmd sem shell (EINVAL).
  shell: process.platform === 'win32'
})

const encerrar = () => {
  if (!child.killed) child.kill('SIGTERM')
}

process.on('SIGINT', encerrar)
process.on('SIGTERM', encerrar)
child.on('exit', (code) => process.exit(code ?? 0))
