# ADR-0024: Run the services as Docker containers

**Status:** Accepted, replaces the "binary + systemd" part of ADR-0007 and ADR-0008

## Context
Until now the pipeline built Go binaries, put them in S3, and every EC2 downloaded its binary and ran it as a systemd service. Locally I already ran everything with Docker (`docker compose`), so there were two ways to start the same thing: an image on my laptop and a bare binary in AWS. A bug in the image or in the systemd unit would only show up in one of them. The instructor also asked for containers.

What limits the choice in the sandbox:
- the EC2 instances have no IAM role, so they can't pull from a private ECR, and ECS / EKS need roles too (task execution role);
- the shards are in private subnets without internet, only S3 through the gateway endpoint (ADR-0007), so they can't pull from Docker Hub or install Docker with `dnf` from the internet.

## Options
1. **Keep binaries + systemd** - works, but two ways to run, no containers.
2. **ECR + ECS** - the usual way in AWS, but needs IAM roles the sandbox doesn't give me.
3. **Docker on the same EC2, the image goes through S3** - the pipeline builds one image, saves it with `docker save`, puts it in S3 next to the old binaries; every instance downloads it with a presigned URL (like before), `docker load`, `docker run`.

## Decision
Option 3.

- One image `kvstore` (multi-stage `Dockerfile`: `golang:1.22` builds, `distroless/static` runs) with both programs. The coordinator runs `kvstore:current coordinator`, a replica runs `kvstore:current shard`.
- The AMI is the ECS-optimized Amazon Linux 2023: it already has Docker, so the private instances need nothing from the internet. The ECS agent is turned off (no ECS cluster). This AMI needs a 30 GB root volume.
- `docker run --network host --restart=always`: the same ports and addresses as before, Docker restarts the container on a crash or reboot.
- Settings go in `/etc/kvstore.env` (`--env-file`), data in `/var/lib/kvnode` (or `/var/lib/kvcoord`) on the host, mounted as `/data`, so the log is on the instance disk like before.
- Prometheus and Grafana run from their official images (the monitoring node is in a public subnet and can pull them).
- The image tag is the git commit, the build version is in `/version` as before.

## Consequences
- (+) The same image locally (`docker compose`) and in AWS.
- (+) Docker restarts a crashed service, and the image is one artifact per commit; rolling back = deploy the old commit's image.
- (+) Works inside the sandbox limits: no IAM roles, no internet for the shards.
- (-) Still no orchestrator: if a machine dies, nothing starts the container somewhere else. ECS would do that if the sandbox had the roles.
- (-) The pipeline still recreates the app stack, so a deploy still has downtime and empties the disks.
- (-) The root volume is 30 GB instead of 8 GB per instance (cents for a 3 h session).

**Where it lives:** `Dockerfile`, `.github/workflows/pipeline.yml` (build, `docker save`, S3), `infra/app.yaml` (`ImageUrl`, user data with `docker run`)
