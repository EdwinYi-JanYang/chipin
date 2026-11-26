import type { LoaderFunctionArgs } from "react-router"

import { proxyApiRequest } from "~/lib/api.server"

export const loader = async ({ request }: LoaderFunctionArgs) =>
  proxyApiRequest(request, { pathname: "/openapi.yaml" })
