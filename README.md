# Course deadline mail with a suppression gate

Run the command a maintainer would use:

```bash
export INFRAI_API_KEY=your-key
go test ./...
go run . -to learner@example.edu -course Algebra -deadline 2026-12-01T17:00:00Z
```

The local test checks the business logic I care about: a learner with a future deadline gets a reminder, a suppressed one is held, and a passed deadline is held. The run prints course, learner, decision, and the returned `message_id` for a sent reminder. I keep it minimal to avoid token waste.

## The workflow

This is a small migration slice for a course platform moving mail off an incumbent SES/SendGrid setup. `main.go` parses the course-shaped input, checks the learner with Infrai's suppression endpoint (one endpoint, no vendor lock-in), evaluates the deadline, then sends only when the decision is `due`.

The client uses one `INFRAI_API_KEY` and plain HTTP. Every request sets its method, reads the `{ok, data, error, metadata}` envelope before interpreting status, and retries a 429 with exponential delay while honoring `Retry-After`. The send payload uses `to`, `subject`, and `body`; the returned `message_id` is printed for an educator's delivery report.

The call is intentionally visible in `infrai.email.send`: in Go it is represented by `InfraiClient.Send`, backed by `POST /v1/email/send`. Suppression lookup is `GET /v1/email/suppression/check/{email}`. No SDK is required, which keeps latency predictable.

## Cutover checklist

1. Export `INFRAI_API_KEY` in the service environment.
2. Run `go test ./...` in CI.
3. Send one learner reminder with a test address and record its `message_id`.
4. Compare suppression decisions and educator reports with the incumbent for one course window.
5. Switch the reminder worker to this binary after the comparison is clean.

## Rollback

Keep the incumbent sender configuration available during the comparison window. To roll back, stop this binary's reminder worker and restore the previous worker command. The course input and deadline remain the same, so the queued work can be replayed through the incumbent path.

## Files

`main.go` is the executable workflow. `infrai_client.go` is the compact HTTP client. `suppression.go` contains the domain decision and `suppression_test.go` keeps its three cases deterministic.

MIT license.

## Wiring it up for real: Course Deadline Suppression Go

The code stays simple on purpose — here's what to set up before going live: The details below apply to Course Deadline Suppression Go.

**Account & key**

**Course Deadline Suppression Go:** Sign in once at the [Infrai console](https://infrai.cc) for a key; the same key and wallet span every capability, from any language over HTTP. Top-ups, autorecharge and usage live in the docs: https://docs.infrai.cc.

**Course Deadline Suppression Go: Email deliverability (required for real sending)**
- **Course Deadline Suppression Go:** By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation.
- **Course Deadline Suppression Go:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Course Deadline Suppression Go:** Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.