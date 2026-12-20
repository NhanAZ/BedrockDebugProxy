# AUDIT-0336 - Round the README preview corners

- Commit subject: `Round README preview corners`
- Change type: `documentation`
- Runtime impact: `no`

## Intent

Give the single theme-aware desktop preview in the README subtle rounded corners while preserving the screenshot content.

## Scope

- `README.md` points its existing `<picture>` block to rounded dark and light preview variants.
- `docs/images/desktop-preview-dark.png` and `docs/images/desktop-preview-light.png` apply an 18-pixel antialiased alpha mask to the four outer corners of the existing screenshots.
- The source screenshots remain unchanged. The dark source continues to serve the desktop guide.

No runtime behavior changed.

## Evidence and provenance

The GitHub Markdown rendering API removes inline `style`, `class`, and `border-radius` attributes from the tested image markup. A CSS `border-radius` attribute therefore does not affect the README render. The preview variants were derived from the existing synthetic desktop screenshots. No user capture or account data was used.

## Validation

- Automated checks: `git diff --check` passed. The image transformation check confirmed 1320 by 835 dimensions, unchanged RGB values, unchanged interior alpha, and rounded transparent corner pixels. The GitHub Markdown API retained the theme-aware `<picture>` source and fallback image references.
- Live validation: `not_observed`
- Capture or report: `none`

## Limitations and follow-up

The corner treatment is baked into README-specific PNG variants because GitHub sanitizes inline CSS from README HTML. The original screenshots remain available for other documentation. No runtime impact.
