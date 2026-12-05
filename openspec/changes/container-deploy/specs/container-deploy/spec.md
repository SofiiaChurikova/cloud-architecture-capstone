# Spec Delta

## Purpose

The coordinator, the replicas and the monitoring run as Docker containers in AWS, from the same image as locally.

## ADDED Requirements

### Requirement: One image per commit
The pipeline SHALL build one image `kvstore` from `Dockerfile` with the coordinator and the shard program and the commit as build version, save it with `docker save | gzip` and upload it to the code bucket under the commit. The app stack SHALL get it as a presigned URL in `ImageUrl`.

#### Scenario: Version
- **WHEN** a commit is deployed
- **THEN** `/version` on the coordinator and on a replica shows that commit

### Requirement: Containers on the instances
Every app instance SHALL load the image and run it with `docker run --network host --restart=always`, settings from `/etc/kvstore.env`, data in a host folder mounted as `/data`. The instances SHALL NOT need internet for this (Docker comes with the AMI, the image comes from S3). Prometheus and Grafana SHALL run from their official images.

#### Scenario: Crash
- **WHEN** the shard process in a container crashes
- **THEN** Docker starts it again and the replica catches up from its log on the host disk

#### Scenario: Private subnet
- **WHEN** a replica starts in a private subnet without internet
- **THEN** it still gets the image (S3 endpoint) and starts
