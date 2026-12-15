# AWS MSK IAM Authentication Extension

| Status    |                                |
| --------- | ------------------------------ |
| Stability | [development]: extension       |


This extension authenticates Kafka components with [Amazon MSK IAM access control](https://docs.aws.amazon.com/msk/latest/developerguide/iam-access-control.html).
It acts as a token source for the Kafka `OAUTHBEARER` SASL mechanism: on every SASL
authentication, it generates a short-lived MSK token by presigning a
`kafka-cluster:Connect` request with AWS SigV4.

AWS credentials are resolved once when the extension starts and are cached, so
credentials are only refreshed when they are within one minute of expiring rather
than on every broker authentication. A single extension instance can be shared by
several Kafka components, which then share the same credentials cache.

## Configuration

| Field                      | Required | Description                                                                 |
| -------------------------- | -------- | --------------------------------------------------------------------------- |
| `region`                   | yes      | AWS region of the MSK cluster, for example `us-east-1`.                     |
| `assume_role::arn`          | no       | ARN of an IAM role to assume for MSK authentication.                        |
| `assume_role::session_name` | no       | Session name for the assumed role. Defaults to an SDK-generated name.       |
| `assume_role::external_id`  | no       | External ID to pass when assuming the role, if the role's trust policy requires one. |
| `assume_role::sts_region`   | no       | Region of the STS endpoint used to assume the role. Defaults to `region`.  |

The `assume_role` fields other than `arn` can only be set together with `arn`.

### Example

```yaml
extensions:
  awsmskiamauth:
    region: us-east-1

exporters:
  kafka:
    brokers:
      - b-1.mycluster.abc123.c2.kafka.us-east-1.amazonaws.com:9098
    tls:
      insecure: false
    auth:
      sasl:
        mechanism: OAUTHBEARER
        oauthbearer_token_source: awsmskiamauth

service:
  extensions: [awsmskiamauth]
  pipelines:
    traces:
      receivers: [otlp]
      exporters: [kafka]
```

### Assuming a role

```yaml
extensions:
  awsmskiamauth:
    region: us-east-1
    assume_role:
      arn: arn:aws:iam::123456789012:role/msk-producer
      session_name: otel-collector
      external_id: my-external-id
```

## Credentials

The extension uses the AWS SDK's default credential chain, which checks, in order:

1. Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`).
2. Shared config and credentials files (`~/.aws/config`, `~/.aws/credentials`), using `AWS_PROFILE` if set.
3. Web identity tokens, as used by EKS IAM Roles for Service Accounts.
4. Container credentials, as used by ECS tasks and EKS Pod Identity.
5. The EC2 instance metadata service.

When `assume_role::arn` is set, the credentials from this chain are used to call
STS `AssumeRole`, and the returned temporary credentials are used to sign MSK tokens.

Credentials are not fetched when the extension starts. A missing or misconfigured
credential source, or a role that cannot be assumed, surfaces as an error on the
first Kafka authentication.

