# Security

## Supported versions

The `0.1.x` line is the current release. Older tags are not supported.

## Reporting a vulnerability

Do not open a public issue for a security problem. Use the repository's
private security advisory form on GitHub:

https://github.com/mcchukwu/address-normalization-geocoding-api/security/advisories/new

If you cannot use GitHub, contact the maintainer through the address on the
repository profile.

Include:

- what you found and why it matters
- the smallest request or command that reproduces it
- the version or commit you tested
- any suggested fix

Never include a real API key, a database password, or customer address text in
a report. Rotate any key you exposed while testing.

## Scope

In scope:

- authentication and authorization bypass
- tenant isolation
- rate-limit bypass
- injection through address text, hints, corrections or request headers
- secrets in logs, errors or the repository
- denial of service through unbounded input

Out of scope:

- accuracy of geocoding results
- missing coverage in OpenStreetMap
- findings that require a compromised host or database

## What the project already does

- API keys are shown once and stored as SHA-256 hashes.
- Scopes are checked per endpoint.
- Request logs hold metadata only by default; raw text is opt-in and expires.
- Production mode refuses static keys and the fixture source.
- Errors use RFC 9457 problem documents and never include the raw address.
