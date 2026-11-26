import { useOutletContext } from "react-router"

import type { AppShellContext } from "~/routes/app-layout"

import type { ShellMe } from "./shell-data"

export const useMe = (): ShellMe => useOutletContext<AppShellContext>().shell.me
