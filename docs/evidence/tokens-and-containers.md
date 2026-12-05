# AWS check: tokens with rights and deploy as containers

Run on 2026-12-05 after merging `scoped-tokens` (ADR-0023, ADR-0024). The pipeline built the image (10.3 MiB), put it in S3 and recreated `capstone-app`. Tokens are in the `API_TOKENS` secret; below `$ME` is my token (`*`) and `$AG` is the agent token (`read,write,delete`, 5 deletes per hour). The token values are not in this file.

## Containers

```
$ curl -s $C/health
{"migration":"idle",...,"n":3,"r":2,"replicas":6,"shards":2,"status":"ok","version":"9d3d400","w":2}

$ curl -s $C/version
{"service":"coordinator","version":"9d3d400"}
```

All 6 replicas (also in the private subnets, without internet) loaded the image from S3 and registered. The version is the merge commit, so the running containers come from this build.

## Rights per token

```
$ curl -s -o /dev/null -w "%{http_code}\n" $C/tables
401                                     # no token
$ curl -s -o /dev/null -w "%{http_code}\n" -H "Authorization: Bearer $AG" $C/tables
200                                     # the agent can read
$ curl -s -o /dev/null -w "%{http_code}\n" -X PUT -H "Authorization: Bearer $AG" -d '{"partition_key":"id"}' $C/tables/test
403                                     # the agent can't create tables (no admin)
$ curl -s -X PUT -H "Authorization: Bearer $ME" -d '{"partition_key":"id"}' $C/tables/users
{"name":"users","partition_key":"id"}   # my token can
```

## Delete limit in the coordinator

I created keys 11-16 with my token, then deleted them with the agent token directly with curl (not through MCP):

```
11: 204
12: 204
13: 204
14: 204
15: 204
16: 429
$ curl -s -H "Authorization: Bearer $ME" $C/tables/users/items/16
{"id":"16"}
```

The 6th delete in one hour got `429` and the key stayed. The limit is counted in the coordinator, so it works without the MCP server too.

## Agent in Claude Desktop

![Agent creates and reads a key, can't create a table](agent-tokens.png)

The agent (MCP server with the agent token) created and read `users/1`. Asked to create the table `orders`, it said it can't: there is no tool for tables, and its token has no `admin` right anyway.
