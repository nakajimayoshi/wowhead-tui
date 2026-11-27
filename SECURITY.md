# Security Policy

## Supported versions

Only the latest release gets security fixes.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability**. Please don't open a public issue.

Include the version (`wowhead-tui -version`), your OS and terminal, and steps or input that reproduce the problem. You should get a reply within 7 days. Once a fix is released, the advisory will be published with credit, unless you'd prefer to stay anonymous.

## Scope

wowhead-tui shows content from wowhead.com, including comments written by any Wowhead user, so that content is treated as untrusted. Issues in scope include:

- terminal escape sequences or other control characters from Wowhead content reaching your terminal
- the app fetching, or opening in your browser, anything other than `https://*.wowhead.com`
- crashes, hangs or runaway memory use caused by crafted articles, comments or server responses
- reading or writing files other than its own options file

Vulnerabilities in Wowhead itself should be reported to Wowhead, not here.
