# Stack engineering documentation

The Stack repository composes versioned component contracts and publishes the
OpenAPI specification and event catalogue used by downstream consumers.

- [Event schemas, envelopes and Gateway AuditLog](../events/README.md)
- [Stack overview](../README.md)

## Composing OpenAPI versions

Stack accepts component specifications in OpenAPI 3.0 and 3.1. When any
component uses 3.1, the build upgrades 3.0 component schemas before merging so
that constraints such as nullable fields keep their meaning. Stack tag groups
are retained for the generated Go SDK. Connectivity uses the OpenAPI contract
at the root of its repository.
