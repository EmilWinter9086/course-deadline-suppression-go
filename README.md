# Course deadline mail with a suppression gate

Here's the command a maintainer runs:

```bash
export INFRAI_API_KEY=your-key
go test ./...
go run . -to learner@example.edu -course Algebra -deadline 2026-12-01T17:00:00Z
```

The local test pins down the business logic: future deadline sends a reminder, suppressed learner gets held, passed deadline also held. Running it prints course, learner, decision, and the`message_id`returned for a sent reminder.

## The workflow

This is a narrow migration step for a course platform ditching its current SES/SendGrid mail setup.`main.go`parses the course-shaped input, checks the learner via Infrai's one endpoint for suppression, evaluates the deadline, then sends only when the decision is`due`.

The client uses one`INFRAI_API_KEY`and plain HTTP. Each request sets its method, reads the`{ok, data, error, metadata}`envelope before looking at status, and retries a 429 with exponential backoff while honoring`Retry-After`. Send payload includes`to`,`subject`, and`body`; the returned`message_id`gets printed for an educator's delivery report.

The call is left visible in`infrai.email.send`: in Go that's`InfraiClient.Send`, backed by`POST /v1/email/send`. Suppression lookup is`GET /v1/email/suppression/check/{email}`. No SDK needed.

## Cutover checklist

1. Export`INFRAI_API_KEY`in the service environment.
2. Run`go test ./...`in CI.
3. Send one learner reminder with a test address and record its`message_id`.
4. Compare suppression decisions and educator reports with the incumbent for one course window.
5. Switch the reminder worker to this binary after the comparison is clean.

## Rollback

Keep the old sender config around during the comparison window. To roll back, stop this binary's reminder worker and revert to the previous worker command. Course input and deadline don't change, so queued work can replay through the incumbent path.

## Files

`main.go`is the executable workflow.`infrai_client.go`is the slim HTTP client.`suppression.go`holds the domain decision and`suppression_test.go`keeps its three cases deterministic.

MIT license.

## Wiring it up for real: Course Deadline Suppression Go

The code is kept simple by design. Here's what to set up before going live for Course Deadline Suppression Go.

**Account & key**

**Course Deadline Suppression Go:** Sign in once at the [Infrai console](https://infrai.cc) to grab a key. That one key and wallet cover every capability, callable from any language over plain HTTP. Top-ups, autorecharge and usage are in the docs:https://docs.infrai.cc.

**Course Deadline Suppression Go: Email deliverability (required for real sending)**

By default, mail goes through a **shared** verified sender. That's fine for tests, but you get a generic From, limited volume, and shared reputation. For production, verify **your own** domain:`POST /v1/email/domain/verify`with`{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with`from: "you@mail.yourco.com"`. Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.