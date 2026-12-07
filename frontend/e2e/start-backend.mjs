import { spawn } from 'node:child_process'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const backendDir = path.resolve(__dirname, '../../backend')
const dbPath = path.join(os.tmpdir(), 'hi-finance-e2e.db')

for (const sufixo of ['', '-journal', '-wal', '-shm']) {
  fs.rmSync(`${dbPath}${sufixo}`, { force: true })
}

const child = spawn('go', ['run', './cmd/server'], {
  cwd: backendDir,
  env: {
    ...process.env,
    PORT: '8082',
    DB_PATH: dbPath
  },
  stdio: 'inherit'
})

const encerrar = () => {
  if (!child.killed) child.kill('SIGTERM')
}

process.on('SIGINT', encerrar)
process.on('SIGTERM', encerrar)
child.on('exit', (code) => process.exit(code ?? 0))
