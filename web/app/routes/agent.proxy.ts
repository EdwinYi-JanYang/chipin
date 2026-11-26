import type { ActionFunctionArgs, LoaderFunctionArgs } from "react-router"

import { proxyApiRequest } from "~/lib/api.server"

export const loader = async ({ request }: LoaderFunctionArgs) =>
  proxyApiRequest(request)

export const action = async ({ request }: ActionFunctionArgs) =>
  proxyApiRequest(request)
