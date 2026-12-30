# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

NYCares Project Welcomer — a serverless notification system that sends welcome/reminder messages to NYCares project attendees.

This is a Go/CDK project deployed to AWS. Primary languages: Go for Lambda functions, TypeScript for CDK infrastructure, YAML for CI/CD (GitHub Actions). Always consider deployment implications when making infrastructure changes.

**Module:** `github.com/Bouzomgi/nycares-project-welcomer`

## Build & Run Commands

### Build all lambdas

```bash
make build
```

This cross-compiles the Lambda functions on the host (`CGO_ENABLED=0 GOOS=linux GOARCH=arm64`; override with `LAMBDA_GOARCH`). Output goes to `lambda-build/`. `make up` runs it before starting LocalStack, so use it rather than `docker compose up`.

### Run tests

```bash
go test ./...
```

### Deploy infrastructure (CDK)

```bash
cd infra && cdk deploy
```

### Run mock server (local dev)

The mock server at [`internal/mockserver/`](internal/mockserver/CLAUDE.md) simulates the NYCares API. Used alongside LocalStack for local AWS services (S3, DynamoDB). It also stands in for Discord.

## Architecture

### Workflow

The CDK stack defines 12 Lambda functions, plus a mock server Lambda when `DEPLOY_MOCKSERVER=true`. In the state machine, two run once per execution and eight run per project inside a Map iterator:

**Top-level (once per execution):**
1. **Login** → authenticate with NYCares API
2. **FetchProjects** → fetch upcoming and today's projects (merges `/upcoming` + `/today` endpoints, deduplicated by project ID)

**Per-project (Map iterator):**
1. **RouteProject** → skip logic (NotTeamLeader, ProjectCancelled, ProjectTooFar, AllNotificationsSent, NotificationsDisabled) + notification type decision (7+ days = welcome, 2+ days = reminder, post-project = thankYou, off unless `NYCARES_THANKYOUENABLED=true`); reads DynamoDB
2. Then one of:
   - **ComputePreProjectMessage** → welcome/reminder: resolves the S3 template ref
   - **GenerateThankYouMessage** → thank-you: generates text with Bedrock from writing samples in S3; also used to regenerate
3. **RequestApprovalToSend** → posts to Discord with buttons; state machine pauses via `waitForTaskToken` callback (ThankYou messages first wait in `WaitForThankYouWindow` until 1 hour after project end)
4. **SendAndPinMessage** → post message to project channel; interpolates `{{projectName}}` in template
5. **RecordMessage** → update DynamoDB tracking
6. **NotifyCompletion** → Discord success notice
7. **ProjectDLQNotifier** → error handler invoked from catch blocks in the Map iterator (same function as DLQNotifier)

**Top-level error handler:**
- **DLQNotifier** → invoked from catch blocks at the top-level execution scope

Two additional Lambdas support the workflow outside the state machine:

- **ApprovalCallback** → Discord interactions endpoint (verifies the Ed25519 signature) that receives the approval decision and resumes the state machine via `SendTaskSuccess`/`SendTaskFailure`
- **OpsAlerts** → subscribed to the ops SNS topic; posts CloudWatch alarms to Discord

### Layered Structure

- **`internal/domain/`** — Domain models: `Auth`, `Project`, `ProjectNotification`
- **`internal/app/`** — Use cases per workflow step (one package per Lambda)
- **`internal/platform/`** — AWS service integrations (S3, DynamoDB, Discord, HTTP with cookie jar)
- **`internal/models/`** — Lambda I/O models for Step Functions serialization
- **`internal/config/`** — YAML config locally, env vars (`NYCARES_` prefix) in Lambda
- **`lambda/`** — 12 entry points, each with `main.go` (init) + `handler.go` (logic)
- **`infra/`** — AWS CDK stack in Go + Step Functions workflow JSON

### Data Flow

Auth cookies, project metadata, message type, and task tokens are passed through the workflow via Lambda I/O models serialized as JSON between steps.

### DynamoDB Schema (`nycares-project-welcomer-notifications` table)

- **Key:** `ProjectName` + `ProjectDate` (composite)
- **Fields:** `HasSentWelcome`, `HasSentReminder`, `HasSentThankYou`, `ShouldStopNotify`, `LastUpdated`, `ProjectId`

## Configuration

Config loads from `config.yaml` locally or environment variables in Lambda (auto-detected). See `config.template.yaml` for structure. Key sections: `aws` (dynamo, s3 endpoints), `account` (credentials), `discord` (see README).

## Development Workflow

Always run `gofmt -w .` from both the repo root and `infra/` before every commit.

## Key Dependencies

- `aws-lambda-go` — Lambda runtime
- `aws-sdk-go-v2` — S3, DynamoDB, SSM, Step Functions clients
- `aws-cdk-go` — Infrastructure as code
- `spf13/viper` — Config management
- `gorilla/mux` — Mock server routing
