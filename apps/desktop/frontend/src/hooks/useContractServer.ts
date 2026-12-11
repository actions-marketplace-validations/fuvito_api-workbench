import { useState } from 'react'
import { openContractWorkspace, stopContractServer } from '@/lib/bridge'
import { withoutTabsIn } from '@/lib/tabState'
import type { Tabs, Workspace } from '@/hooks/appTypes'

type Params = {
  tabs: Tabs
  workspace: Workspace
  switchToExplorer: () => void
  onError: (message: string) => void
}

export function useContractServer({ tabs, workspace, switchToExplorer, onError }: Params) {
  const [contractPort, setContractPort] = useState(0)
  const [contractWorkspace, setContractWorkspace] = useState('')
  const [contractStarting, setContractStarting] = useState(false)

  async function handleStartContractServer() {
    if (contractStarting) return
    setContractStarting(true)
    try {
      const result = await openContractWorkspace()
      if (result.error) { onError(result.error); return }
      setContractPort(result.port)
      setContractWorkspace(result.workspacePath ?? '')
      await workspace.refreshWorkspace()
      switchToExplorer()
      tabs.openWorkspaceTab()
    } finally {
      setContractStarting(false)
    }
  }

  async function handleStopContractServer() {
    const port = contractPort
    const wsPath = contractWorkspace
    await stopContractServer()
    setContractPort(0)
    setContractWorkspace('')
    if (wsPath) {
      tabs.setTabsState(prev => withoutTabsIn(prev, port > 0 ? `http://localhost:${port}` : null, wsPath))
      await workspace.refreshWorkspace()
    }
  }

  return { contractPort, contractStarting, handleStartContractServer, handleStopContractServer }
}
