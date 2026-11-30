# Security Policy

## Supported versions

Only the [latest release](https://github.com/Schengatto/vscode-stack-launcher/releases/latest)
receives security fixes.

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report them privately through
[GitHub private vulnerability reporting](https://github.com/Schengatto/vscode-stack-launcher/security/advisories/new).
Include a description of the issue, the steps to reproduce it, the affected version and
your operating system.

You can expect a first answer within 7 days. Once the issue is confirmed, a fix is released
as soon as possible and the advisory is published with credit to the reporter, unless you
prefer to stay anonymous.

## Scope

The launcher runs the `code` command and installs the extensions listed in `stacks.conf`
from the Visual Studio Marketplace (or Open VSX for VSCodium). Vulnerabilities in VS Code
or in third-party extensions should be reported to their maintainers.
