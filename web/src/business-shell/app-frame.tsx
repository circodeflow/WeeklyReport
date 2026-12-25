import { type ReactNode } from 'react'
import {
  type AppRouteLike as CoreBusinessRouteObject,
  type ShellOptions as CoreBusinessShellOptions,
  TypicalPageAppFrameCore,
} from "./app-frame-core"
import { businessShellOptions as defaultBusinessShellOptions } from "./routes"

export type BusinessRouteObject = CoreBusinessRouteObject
export type BusinessShellOptions = CoreBusinessShellOptions

export const hiuiDesignFormalShell = 'official-managed-host-shell-wrapper'

// Keep the first formal business shell as a thin wrapper over the managed official host core.
export function TypicalPageAppFrame({
  routes,
  children,
  shellOptions,
}: {
  routes: BusinessRouteObject[]
  children: ReactNode
  shellOptions?: BusinessShellOptions
}) {
  const mergedShellOptions: BusinessShellOptions = {
    ...defaultBusinessShellOptions,
    ...(shellOptions ?? {}),
  }

  return (
    <TypicalPageAppFrameCore routes={routes} shellOptions={mergedShellOptions}>
      {children}
    </TypicalPageAppFrameCore>
  )
}

export function BusinessAppFrame(props: {
  routes: BusinessRouteObject[]
  children: ReactNode
  shellOptions?: BusinessShellOptions
}) {
  return <TypicalPageAppFrame {...props} />
}

export default BusinessAppFrame
