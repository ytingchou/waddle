// Loaded explicitly for Waddle jobs only. Never forward tool arguments or results.
import { execFileSync } from "node:child_process"
export default function bridge(pi: any) {
  const { WADDLE_EXE, WADDLE_TASK } = process.env
  if (!WADDLE_EXE || !WADDLE_TASK) return
  for (const type of ["agent_start", "tool_execution_start", "tool_execution_end", "agent_end"]) {
    pi.on(type, (event: any) => {
      const label = type + (event.toolName ? " " + event.toolName : "")
      try {
        execFileSync(WADDLE_EXE, ["event", WADDLE_TASK, label], {timeout: 4000, stdio:"ignore",windowsHide:true})
      } catch { /* telemetry must not abort the user's session */ }
    })
  }
}
