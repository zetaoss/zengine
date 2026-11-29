import type { ConsoleLogLevel } from '#shared/utils/console.ts'

export interface SandboxLog {
  level: ConsoleLogLevel
  args: unknown[]
}
