# Proposal

## Why

In AWS the services run as bare Go binaries under systemd, while locally they run as Docker containers. Two ways to run the same code is a source of bugs, and the instructor asked for containers. The sandbox has no IAM roles (no ECR / ECS) and the shards have no internet, so the image has to reach them the same way the binaries did: through S3.

## What Changes

- The pipeline builds one Docker image from `Dockerfile` (both programs), saves it with `docker save`, and puts it in S3 instead of the binaries
- The app stack takes `ImageUrl` instead of `CoordinatorBinaryUrl` and `ShardBinaryUrl`
- Every instance uses the ECS-optimized Amazon Linux 2023 AMI (Docker is already there), loads the image and runs it with `docker run --network host --restart=always`, settings in an env file, data on the host disk
- Prometheus and Grafana run from their official images
- The laptop programs (MCP, ops MCP, autoscaler) stay binaries

## Capabilities

### New Capabilities

- `container-deploy`: how the services are packed and started in AWS

### Modified Capabilities

None. Earlier specs are not archived yet.

## Impact

- `Dockerfile` (build version), `.github/workflows/pipeline.yml`, `infra/app.yaml`, ADR-0024, README
- Out of scope: ECR / ECS (no IAM roles in the sandbox), deploys without downtime
