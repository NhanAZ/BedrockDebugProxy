# Web viewer validation

The capture viewer is a user-facing research surface. A broken HTML, CSS, JavaScript asset, API response, or interaction can make packet evidence unavailable even when the proxy and capture remain healthy.

## Same-change rule

Any change that may affect the viewer must update the page and its validation in the same coherent change. This includes files under `internal/viewer`, embedded assets, the `view` command, `run --web-viewer`, viewer HTTP handlers, and capture fields consumed by the page. Do not defer the viewer repair to a later commit or treat a successful Go build as evidence that the page works.

## Automated checks

Run the project gate from a clean checkout or before committing:

```powershell
.\tools\format.ps1
.\tools\quality.ps1
```

The gate runs these checks for the embedded viewer.

- It serves and checks the HTML, CSS, JavaScript, and font routes through the viewer HTTP test.
- It verifies that the page links its required assets and filter controls.
- It checks the embedded JavaScript with `node --check internal/viewer/assets/app.js`.
- It runs the complete Go test, build, static-analysis, vulnerability, license, artifact, and whitespace checks.

The quality workflow runs the same gate on GitHub Actions. A local pass is not a substitute for the required post-push CI result.

## Playwright browser checks

The Playwright suite starts the real Go viewer handler with a temporary synthetic capture and exercises the embedded HTML, JavaScript, CSS, and API responses in Chromium. It does not read an existing user or private capture. Run it from the frontend directory:

```powershell
Push-Location internal/viewer/web
npm ci
npx playwright install chromium
npm run test:e2e
Pop-Location
```

The responsive check covers 320, 390, 768, 1024, and 1440 pixel widths. It checks that the document and body do not scroll horizontally, the event stream and inspector stack below 1024 pixels, and the two panels sit side by side at and above that breakpoint. It also narrows the desktop stream panel to its 32-percent minimum and verifies the filters switch to two columns without clipping. On narrow screens, the event table remains the horizontally scrollable region. A second flow selects a synthetic event and opens its blob preview. GitHub Actions runs these checks alongside the Go quality jobs.

At 320 pixels, check that the first event name, verification badge and default filter values fit. Tab from Channel into the stream. Step with the arrows, move to the page edges, toggle a bookmark and open the inspector with Enter. Switch to Blob Bytes and use Escape to return without clearing the selection. Check that navigation inside a search field leaves focus in that field.

The diagnostics test supplies synthetic verification failures and long option values. It checks keyboard scrolling, wrapping and focus restoration from both the diagnostics panel and shortcut dialog. The progress test simulates verification finishing during a refresh. It checks the status region and focus without requiring a network session.

The exact filter regression pauses the closing animation, resets a packet ID of zero and reopens the form. Check that the old ID is absent before applying an inclusive byte range.

The dropdown flow opens every shared select used for direction, channel, rows per page, traffic group, and wire-field highlighting, both searchable filter popovers, the Exact Filters panel, and the Marked Events panel. It injects only synthetic wire-field metadata into the test response, selects a field, and asserts that the rendered viewer has no native `<select>` controls.

## Browser smoke check

Open the direction dropdown and check that both its viewport and the scroll lock styles load without content security policy errors. The HTML response gives the embedded stylesheet a fresh nonce, which the viewer passes to Radix Select and the existing scroll lock style helper. The script policy remains self-only. Check that a byte match spanning two rows highlights both digits of every byte in the hex view.

For a presentation or interaction change, commit the change and build the exact revision:

```powershell
.\tools\build.ps1 -Version web-check
.\bin\bedrock-engineering-suite.exe view --no-open CAPTURE_DIRECTORY
```

Open the printed loopback URL in a browser. Confirm that the page loads without a blank or partially rendered state and that the browser console has no errors. Exercise the affected controls. For the general viewer, also select a filter, reset it, open an event, inspect decoded details, inspect a blob preview, and verify that the page remains read-only. For `view --live` or `run --web-viewer`, confirm that new complete events appear, Follow live selects the newest matching event and scrolls it into view, and the final verification state is reached after the capture closes.

For a change to event selection, open **Exact filters** and test a zero packet ID, an inverted range and an inclusive byte bound. Compare matching sequences with `inspect` on a closed fixture. Test removing one chip, clearing exact conditions while keeping a text search and resetting the whole selection. Open **Traffic**, compare its counts with the chosen observation kind across all pages and jump to the first event of a peak on a later page.

For live pagination, start with a single event in a synthetic fixture. Append more than a page of complete events and close the manifest before the next refresh. Check the final selected sequence with Follow live enabled, with a size filter that excludes the final event and with following paused. The first two cases must reach the last match. The paused case must retain the previous page and selection. Reopen the closed fixture to confirm it starts on page one.

Mark two events on different pages. Confirm the total in **Traffic** while showing marked events only. Compare a known field and byte change. Check that the downloaded JSON Lines agree with the selected source lines and that clearing filters preserves marks. Clear the marks and test packet ID exclusions on an unnamed raw event.

Enter an incomplete expression such as `received and (` in **Display filter** and verify the error leaves the current result intact. Correct the expression, compare the event count and traffic with the same CLI filter, then remove the chip and check the original result.

Record the exact binary revision, capture identifier, browser smoke result, and any remaining platform-specific rendering limits in the commit audit. Keep captures and sensitive viewer URLs out of Git.

For datagram changes, open a closed synthetic RakNet session, select `transport.datagram` and compare the Traffic observations, directions and raw preview with CLI inspection. Check the browser console.

Select a native NetworkSettings observation and switch to Blob Bytes. Check the compression threshold and final recovery byte against the CLI, clear the highlight by choosing a search mode and repeat on a split UDP frame.
