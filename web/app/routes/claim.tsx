import { CheckCircle2, HandCoins, KeyRound, ShieldQuestion } from "lucide-react"
import type { LoaderFunctionArgs } from "react-router"
import {
  data,
  Link,
  redirect,
  useLoaderData,
  useSearchParams,
} from "react-router"

import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import { Button, buttonVariants } from "~/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "~/components/ui/card"
import { Field, FieldDescription, FieldLabel } from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import {
  claimStatusMessage,
  formatTimestamp,
  USER_CODE_LENGTH,
} from "~/features/agent-claim/agent-claim"
import { useAgentClaim } from "~/features/agent-claim/use-agent-claim"
import { getOptionalUser } from "~/lib/auth.server"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { headers, user } = await getOptionalUser(request)

  if (!user) {
    const requestUrl = new URL(request.url)
    const returnTo = `${requestUrl.pathname}${requestUrl.search}`

    throw redirect(
      `/auth/google/start?return_to=${encodeURIComponent(returnTo)}`
    )
  }

  return data({ user }, { headers })
}

export default function ClaimPage() {
  const { user } = useLoaderData<typeof loader>()
  const [searchParams] = useSearchParams()
  const claimAttemptToken = searchParams.get("claim_attempt_token") ?? ""
  const { claim, code, error, isLoading, isSubmitting, setCode, submit } =
    useAgentClaim(claimAttemptToken)

  const isConfirmed = claim?.status === "claimed" || claim?.status === "issued"
  const canSubmit = Boolean(claim) && claim?.emailMatches && !isConfirmed

  return (
    <main className="min-h-svh bg-background text-foreground">
      <div className="mx-auto flex min-h-svh w-full max-w-xl flex-col justify-center px-4 py-12">
        <Link className="mb-8 flex items-center gap-2.5" to="/">
          <span className="flex size-8 items-center justify-center rounded-[9px] bg-primary text-primary-foreground">
            <HandCoins className="size-4" />
          </span>
          <span className="font-heading font-semibold text-[1.35rem] tracking-tight">
            ChipIn
          </span>
        </Link>

        <div className="flex items-center gap-3">
          <span className="flex size-10 items-center justify-center rounded-full bg-primary/10 text-primary">
            <KeyRound className="size-5" />
          </span>
          <div>
            <h1 className="font-heading font-semibold text-2xl tracking-tight">
              Confirm agent access
            </h1>
            <p className="text-muted-foreground text-sm">
              An agent is asking to act on your behalf in ChipIn.
            </p>
          </div>
        </div>

        {!claimAttemptToken ? (
          <Alert className="mt-6" variant="destructive">
            <ShieldQuestion />
            <AlertTitle>This link is incomplete</AlertTitle>
            <AlertDescription>
              Open the link the agent gave you — it carries the code for this
              request.
            </AlertDescription>
          </Alert>
        ) : null}

        <Card className="mt-6">
          <CardHeader>
            <CardTitle>Your confirmation code</CardTitle>
            <CardDescription>
              Type the {USER_CODE_LENGTH}-digit code the agent showed you. It
              goes into this page, not back to the agent.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            {isLoading ? (
              <p className="text-muted-foreground text-sm">
                Loading this request...
              </p>
            ) : claim ? (
              <>
                <dl className="space-y-2 text-sm">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <dt className="text-muted-foreground">Signed in as</dt>
                    <dd className="font-medium">{claim.signedInEmail}</dd>
                  </div>
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <dt className="text-muted-foreground">
                      Account the agent asked for
                    </dt>
                    <dd className="font-medium">{claim.loginHint}</dd>
                  </div>
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <dt className="text-muted-foreground">Request expires</dt>
                    <dd>{formatTimestamp(claim.claimExpiresAt)}</dd>
                  </div>
                </dl>

                {!claim.emailMatches && (
                  <Alert>
                    <ShieldQuestion />
                    <AlertTitle>Wrong account</AlertTitle>
                    <AlertDescription className="space-y-3">
                      <p>
                        This request is for {claim.loginHint}, but you are
                        signed in as {claim.signedInEmail}.
                      </p>
                      <Link
                        className={buttonVariants({
                          size: "sm",
                          variant: "outline",
                        })}
                        to={`/auth/google/start?return_to=${encodeURIComponent(
                          `/claim?claim_attempt_token=${claimAttemptToken}`
                        )}`}
                      >
                        Sign in with a different account
                      </Link>
                    </AlertDescription>
                  </Alert>
                )}

                {isConfirmed ? (
                  <Alert>
                    <CheckCircle2 />
                    <AlertTitle>Request confirmed</AlertTitle>
                    <AlertDescription>
                      You can close this page. The agent picks up its own API
                      key on its next poll, and you can rename or revoke that
                      key any time under Agents &amp; API keys.
                    </AlertDescription>
                  </Alert>
                ) : (
                  <form
                    className="space-y-4"
                    onSubmit={(event) => {
                      event.preventDefault()
                      void submit()
                    }}
                  >
                    <Field data-invalid={Boolean(error)}>
                      <FieldLabel htmlFor="agent-claim-code">
                        Confirmation code
                      </FieldLabel>
                      <Input
                        aria-invalid={Boolean(error)}
                        autoComplete="one-time-code"
                        autoFocus
                        disabled={!canSubmit}
                        id="agent-claim-code"
                        inputMode="numeric"
                        maxLength={USER_CODE_LENGTH + 1}
                        onChange={(event) => setCode(event.target.value)}
                        placeholder="123456"
                        value={code}
                      />
                      <FieldDescription>
                        {claimStatusMessage(claim)}
                      </FieldDescription>
                    </Field>

                    {error ? (
                      <p className="text-destructive text-sm">{error}</p>
                    ) : null}

                    <Button disabled={!canSubmit || isSubmitting} type="submit">
                      {isSubmitting ? "Confirming..." : "Confirm request"}
                    </Button>
                  </form>
                )}
              </>
            ) : (
              <p className="text-destructive text-sm">
                {error ?? "This claim request could not be loaded."}
              </p>
            )}
          </CardContent>
        </Card>

        <p className="mt-6 text-muted-foreground text-sm">
          Signed in as {user.email ?? user.name}.{" "}
          <Link className="underline underline-offset-4" to="/app">
            Go to the app
          </Link>
        </p>
      </div>
    </main>
  )
}
