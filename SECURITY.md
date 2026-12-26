# Security

Report vulnerabilities privately through the repository's Security tab when enabled, or contact the maintainer privately. Include affected tag, OS, minimal reproduction and impact. Omit credentials, raw preferences and identifying captures. Do not open a public issue for unpatched vulnerabilities.

Only the current development line receives fixes until a product defines a support window. The daemon defaults to loopback and has no authentication. Keep it local. Require authenticated TLS and authorization before exposing any data or remote commands. Store secrets in the platform keychain, never preferences. Verify release checksums from a trusted source and configure platform signing before distribution.
