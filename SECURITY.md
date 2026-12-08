# Security policy

Promptpaper runs on your computer, reads files you point it at, downloads URLs you give it and writes into Wallpaper Engine's project folder. Security problems in those paths matter.

## Reporting a vulnerability

Please do not open a public issue. Report it privately through GitHub: on the repository's **Security** tab, choose **Report a vulnerability**.

Include what you found, how to reproduce it and what an attacker could do with it. You will get an answer within a week.

Examples of what counts:

- Writing or reading files outside the project folder (path traversal)
- A tool that can be tricked into overwriting an existing project or user file
- Downloads that bypass the size limit or the http(s)-only rule
- Anything that runs code outside Wallpaper Engine's sandbox

## Supported versions

Only the latest release receives security fixes.
