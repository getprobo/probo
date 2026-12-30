Move to [probo.com/docs](https://www.probo.com/docs)

For self-hosted agents, see [Amazon Bedrock setup and IAM permissions](../contrib/helm/charts/probo/README.md#amazon-bedrock).
Enabling Bedrock registers the provider. To select it, set the default
or individual agent's provider to `bedrock` and specify its model ID or
inference profile. Agents inherit a model only on the default provider.
For example, to keep OpenAI as the default and use Bedrock for vetting,
enable Bedrock and set `PROBOD_AGENT_THIRD_PARTY_VETTER_PROVIDER=bedrock`
and `PROBOD_AGENT_THIRD_PARTY_VETTER_MODEL_NAME` to the profile ID.

Bedrock agents accept only assistant replies, reject incomplete streams
and check the entire tool batch against the advertised parameters before
starting any call.
