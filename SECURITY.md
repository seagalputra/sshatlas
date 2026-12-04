# Security Policy

## Supported versions

Only the latest release receives security fixes.

## Reporting a vulnerability

Please do not open a public issue for security problems.

Use GitHub's private vulnerability reporting:

https://github.com/seagalputra/sshatlas/security/advisories/new

Include the affected version, your operating system, a description of the
issue, and steps to reproduce if possible. You should receive a response within
a few days.

## Scope

`sshatlas` reads SSH config files and executes the system `ssh` binary. Reports
about shell injection through parsed config values, path traversal in `Include`
handling, or unsafe handling of the config file are especially relevant.
