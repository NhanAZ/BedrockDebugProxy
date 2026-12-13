# AUDIT-0301 - Follow the last matching event at closure

## Evidence and scope

Clean stamped `433563ef770722cfd5c9437fcff4a705401e4e4e` passed the exact filter Chrome check on the 650-event synthetic fixture. An inverted range was rejected, then ID zero, hop two, size 60 and an upper sequence of one matched a single event. The chart jumped to it. Removing the sequence chip included sequence 154. Clear exact preserved a 32-event text search. Reset restored 650 events. No console warnings or errors appeared.

The live test on both `802c69c` and `433563e` started with one synthetic event and appended 649 records immediately before closing the manifest. Chrome showed Verified and 650 events but stayed on the first page with the first event selected even when following. The previous [server-side indexing fix](../fix-history.md#fix-0163---retain-the-final-live-viewer-events) still holds. The current problem is [FIX-0190](../fix-history.md#fix-0190---follow-the-last-matching-event-when-the-manifest-closes).

Keep the preceding live state for one refresh. Use a single predicate for the request and the selection. The next closed refresh uses normal pagination. Changes are limited to the React application, shared browser logic and tests, embedded script, analysis guide, changelog and fix history. No capture, HTTP contract, dependency, importer or protocol change. No external source was used.

## Validation and follow-up

The new Node regression reproduced the missing tail parameter before the fix. The TypeScript check caught optional arguments on the helper and passed after explicit defaults. All twelve browser logic tests and the production bundle build passed. Existing Vite configuration and bundle size warnings remain.

The Chrome precheck selected sequence 650 with Follow live, 647 with the maximum size set to 60 bytes and one when paused. The filtered tail contained matches 182-281. Independent fixture enumeration confirmed 281 matches ending at sequence 647. All three checks reported zero console warnings or errors. Repeat these checks on a clean stamped executable. No public server, account, retail session or release check was involved.

The canonical formatter and tools/quality.ps1 -Race passed. Static analysis and the vulnerability scan had zero findings.
