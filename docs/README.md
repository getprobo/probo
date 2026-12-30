Move to [probo.com/docs](https://www.probo.com/docs)

For self-hosted agents, see [Amazon Bedrock setup and IAM permissions](../contrib/helm/charts/probo/README.md#amazon-bedrock).
Enabling Bedrock registers the provider. To select it, set the default
or individual agent's provider to `bedrock` and specify its model ID or
inference profile. Agents inherit a model only on the default provider.

To keep an existing OpenAI default and use Bedrock for third-party
vetting, add these settings to the `probod-bootstrap` environment.
This example uses a US cross-region inference profile.

```sh
export PROBOD_BEDROCK_ENABLED=true
export PROBOD_BEDROCK_REGION=us-east-1
export PROBOD_AGENT_THIRD_PARTY_VETTER_PROVIDER=bedrock
export PROBOD_AGENT_THIRD_PARTY_VETTER_MODEL_NAME=us.anthropic.claude-haiku-4-5-20251001-v1:0
```

Bedrock agents accept only assistant replies, reject incomplete streams
and check the entire tool batch against the advertised parameters before
starting any call.
