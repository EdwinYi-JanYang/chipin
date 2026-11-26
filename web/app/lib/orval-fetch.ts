const NO_BODY_STATUS_CODES = new Set([204, 205, 304])

const getErrorDetail = (data: unknown) => {
  if (
    typeof data === "object" &&
    data !== null &&
    "detail" in data &&
    typeof data.detail === "string" &&
    data.detail.length > 0
  ) {
    return data.detail
  }

  if (typeof data === "string" && data.length > 0) {
    return data
  }

  return null
}

const parseResponseData = async (response: Response) => {
  if (NO_BODY_STATUS_CODES.has(response.status)) {
    return {}
  }

  const bodyText = await response.text()
  if (!bodyText) {
    return {}
  }

  try {
    return JSON.parse(bodyText)
  } catch {
    return bodyText
  }
}

export class ApiError<ErrorData = unknown> extends Error {
  readonly data: ErrorData
  readonly headers: Headers
  readonly status: number

  constructor({
    data,
    headers,
    status,
    statusText,
  }: {
    data: ErrorData
    headers: Headers
    status: number
    statusText: string
  }) {
    super(
      getErrorDetail(data) ??
        (statusText || `Request failed with status ${status}.`)
    )
    this.name = "ApiError"
    this.data = data
    this.headers = headers
    this.status = status
  }
}

export const customFetch = async <T>(
  url: string,
  init?: RequestInit
): Promise<T> => {
  const response = await fetch(url, {
    credentials: "include",
    ...init,
  })
  const data = await parseResponseData(response)

  if (!response.ok) {
    throw new ApiError({
      data,
      headers: response.headers,
      status: response.status,
      statusText: response.statusText,
    })
  }

  return {
    data,
    headers: response.headers,
    status: response.status,
  } as T
}

export type ErrorType<Error> = ApiError<Error>
export type BodyType<BodyData> = BodyData
