# AUDIT-0291 - Shorten the project README

## Intent and scope

Rewrite README.md as a concise introduction with capture setup, inspection,
headless control, archive usage and links to detailed guides. Remove the
requested slogan and the AI-assisted development section. Retain supported
protocol metadata, authentication boundaries, content ownership, server
policy guidance and license attribution. No runtime impact.

## Evidence and validation

Reviewed the previous README, documentation history and current CLI help.
Checked all 17 local documentation links, required removals and whitespace.
The README decreased from 2,414 to 524 words and from 222 to 80 lines.
The root quality gate passed before committing. No live session is needed
for this documentation-only change.

## Limits and follow-up

Detailed procedures remain in the linked guides. No public interface,
capture contract or release artifact changes. No follow-up runtime work.
