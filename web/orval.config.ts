import { defineConfig } from "orval"

const config = {
  api: {
    input: {
      target: "../api/openapi/openapi.json",
    },
    output: {
      clean: true,
      client: "react-query",
      httpClient: "fetch",
      mode: "single",
      target: "./app/generated/api/client.ts",
      schemas: "./app/generated/api/model",
      formatter: "biome",
      override: {
        mutator: {
          path: "./app/lib/orval-fetch.ts",
          name: "customFetch",
        },
        query: {
          useMutation: true,
          useQuery: true,
        },
      },
    },
  },
}

export default defineConfig(config as never)
