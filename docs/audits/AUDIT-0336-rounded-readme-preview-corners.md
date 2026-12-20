# AUDIT-0336 - Round the README preview corners

- Commit subject: `Round README preview corners`
- Change type: `documentation`
- Runtime impact: `no`

## Intent

Give the single theme-aware desktop preview in the README subtle rounded corners while preserving the screenshot content.

## Scope

- `README.md` points its existing `<picture>` block to rounded dark and light preview variants.
- `docs/images/desktop-preview-dark.png` and `docs/images/desktop-preview-light.png` apply a 36-pixel antialiased alpha mask to the four outer corners of the current README screenshots. The larger radius remains visible at the README's rendered width.
- `docs/images/desktop.png` remains the standalone image used by the desktop guide.

No runtime behavior changed.

## Evidence and provenance

The GitHub Markdown rendering API removes inline `style`, `class`, and `border-radius` attributes from the tested image markup. A CSS `border-radius` attribute therefore does not affect the README render. The preview variants were derived from the existing synthetic desktop screenshots. No user capture or account data was used.

## Validation

- Automated checks: `git diff --check` passed. The current 1920 by 1020 preview files match the committed screenshot RGB values exactly. Interior alpha is unchanged, and all four corners have transparent and antialiased pixels. The 36-pixel source radius scales to about 20 pixels at the current README display width. The GitHub Markdown API retained the theme-aware `<picture>` source and fallback image references.
- Live validation: `not_observed`
- Capture or report: `none`

## Limitations and follow-up

The corner treatment is baked into README-specific PNG variants because GitHub sanitizes inline CSS from README HTML. A project rename recaptured both README images and replaced their rounded alpha masks with opaque square corners. The corner mask has now been restored to the new light and dark screenshots without changing their RGB content. The source radius was increased from 18 to 36 pixels after the first result appeared too subtle at the rendered width. No runtime impact.
