import type { ActionFunctionArgs, LoaderFunctionArgs } from "react-router"

import { proxyStreamingApiRequest } from "~/lib/api.server"

export const loader = async ({ request }: LoaderFunctionArgs) =>
  proxyStreamingApiRequest(request)

export const action = async ({ request }: ActionFunctionArgs) =>
  proxyStreamingApiRequest(request)
