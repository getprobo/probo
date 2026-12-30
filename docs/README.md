Move to [probo.com/docs](https://www.probo.com/docs)

For self-hosted agents, see [Amazon Bedrock setup and IAM permissions](../contrib/helm/charts/probo/README.md#amazon-bedrock).
Enabling Bedrock registers the provider. To select it, set the default
or individual agent's provider to `bedrock` and specify its model ID or
inference profile. Agents inherit a model only on the default provider.

Bedrock agents accept only assistant replies, reject incomplete streams
and check the entire tool batch against the advertised parameters before
starting any call.
