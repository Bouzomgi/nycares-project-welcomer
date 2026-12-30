# NYCares Project Welcomer

A serverless notification system that sends welcome, reminder, and thank-you messages to NYCares project attendees. Built with Go, AWS Lambda, and Step Functions.

## How It Works

A Step Functions state machine orchestrates the workflow, running once daily for each upcoming project:

```mermaid
sequenceDiagram
    participant SF as Step Functions
    participant Login as Login Lambda
    participant Fetch as FetchProjects Lambda
    participant RouteProject as RouteProject Lambda
    participant Compute as ComputePreProjectMessage /<br/>GenerateThankYouMessage
    participant Request as RequestApproval Lambda
    participant User as Approver (SNS)
    participant Callback as ApprovalCallback Lambda
    participant Send as SendAndPin Lambda
    participant Record as RecordMessage Lambda
    participant Notify as NotifyCompletion Lambda
    participant DLQ as DLQNotifier Lambda

    SF->>Login: Authenticate
    Login-->>SF: Auth cookies

    SF->>Fetch: Get upcoming + today's projects
    Fetch-->>SF: Merged project list (deduped by ID)

    loop For each project
        SF->>RouteProject: Check DynamoDB, apply skip logic, decide message type
        alt Too far / already sent / all notifications sent
            RouteProject-->>SF: Skip (EndProjectIteration)
        else Welcome, Reminder, or ThankYou needed
            RouteProject-->>SF: Message type + targetSendTime
            SF->>Compute: Resolve template, or generate thank-you
            Compute-->>SF: S3 ref or generated text

            note over SF: ThankYou only: Wait until 1h after project end
            SF->>Request: Publish approval request (SNS)
            Request-->>User: Approve/Reject links
            User->>Callback: Click approve or reject
            Callback->>SF: SendTaskSuccess / SendTaskFailure

            alt Approved
                SF->>Send: Fetch template from S3, send & pin message
                SF->>Record: Update DynamoDB
                SF->>Notify: Send completion notification (SNS)
            else Rejected
                SF->>DLQ: Send failure notification
            end
        end
    end
```

### Message Timing

| Message  | Window                              |
|----------|-------------------------------------|
| Welcome  | 7 days before → project date        |
| Reminder | 2 days before → project date        |
| ThankYou | 1 hour after project end            |

Each project (identified by name + date) receives at most one of each message type. State is tracked in DynamoDB. Message templates support `{{projectName}}` interpolation.

## Project Structure

```
├── lambda/                  # 12 Lambda entry points
├── internal/
│   ├── app/                 # Use cases (one per Lambda)
│   ├── domain/              # Domain models (Auth, Project, Notification)
│   ├── models/              # Lambda I/O serialization for Step Functions
│   ├── platform/            # AWS service integrations (DynamoDB, S3, SNS, HTTP)
│   ├── config/              # YAML/env var config loader
│   ├── endpoints/           # API URL constants
│   └── mockserver/          # Local mock of NYCares API
├── infra/                   # AWS CDK stack (Go)
├── e2e/                     # E2E tests (LocalStack locally, AWS in CI)
├── seed/                    # S3 seed data for local dev
└── docker-compose.yaml      # LocalStack + mock server + CDK deploy + S3 seeding
```

## Getting Started

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- AWS CDK (for production deployment)

### Local Development

Start all services (LocalStack, mock server, CDK deploy, S3 seeding):

```bash
make up
```

This spins up:
- **LocalStack** — local AWS (DynamoDB, S3, SNS, Step Functions, Lambda, API Gateway)
- **Mock server** — simulates the NYCares API
- **CDK deploy** — provisions all infrastructure in LocalStack
- **S3 seeding** — uploads message templates

### Running Tests

```bash
# Unit tests
make test

# E2E tests (requires docker compose up)
make e2e

# Format code
make fmt

# Lint
make lint
```

### Trigger a Workflow Execution

```bash
awslocal stepfunctions start-execution \
  --state-machine-arn arn:aws:states:us-east-1:000000000000:stateMachine:project-notifier-workflow
```

### Configuration

Locally, config loads from `config.yaml`. In Lambda, environment variables with the `NYCARES_` prefix are used. See `config.template.yaml` for the full structure.

| Variable                | Description                                    |
|-------------------------|------------------------------------------------|
| `NYCARES_CURRENT_DATE`  | Override current date (YYYY-MM-DD) for testing |
| `NYCARES_API_BASE_URL`  | Override NYCares API base URL                  |

## DynamoDB Schema

**Table:** `nycares-project-welcomer-notifications`

| Attribute          | Type    | Description                          |
|--------------------|---------|--------------------------------------|
| `ProjectName` (PK) | String  | Project name                         |
| `ProjectDate` (SK) | String  | Project date (YYYY-MM-DD)            |
| `HasSentWelcome`   | Boolean | Welcome message sent                 |
| `HasSentReminder`  | Boolean | Reminder message sent                |
| `HasSentThankYou`  | Boolean | Thank-you message sent               |
| `ShouldStopNotify` | Boolean | Disable notifications (cancelled)    |
| `LastUpdated`      | String  | ISO timestamp of last update         |

## CI/CD

- **PR to main:** Format check, vet, unit tests, and e2e tests against an ephemeral `-ci` stack in AWS (removed by the hourly cleanup workflow after 24 idle hours)
- **Push to main:** CDK deploy to AWS

## Tear Down

```bash
make down
```
