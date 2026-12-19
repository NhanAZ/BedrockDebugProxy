# ADR 0026 - A separate Windows desktop workspace

## Decision

The CLI and the read-only viewer serve different trust boundaries. Keep both usable independently. Build a Windows desktop application in a separate Go module with Wails v2, WebView2 and the existing React, Radix and shadcn/ui frontend. Compile its assets separately. Use the Wails window APIs for sizing and window controls. The original system frame could leave its caption outside the visible work area at desktop scaling. The workspace and reader now share explicit controls in their draggable headers. The normal close guard still applies.

The workspace can start tasks, handle private data and choose files. Adding these capabilities to the loopback viewer would give an HTTP client access to process control. Instead the native bridge accepts a fixed command set and runs the adjacent trusted CLI binaries with separate arguments. The same CLI validators, capture recorder, account store, pack importer and exporters stay authoritative. A second UI-specific implementation of the protocol or a shell command interpreter would risk diverging behavior.

Mount the existing React packet viewer in the native window. Its read-only GET requests use the existing handler through the in-process asset server. No desktop control API listens on a TCP port. Retain the original CLI viewer for browser workflows.

## Consequences

Ship the desktop binary alongside the two CLI programs in a trusted directory. Use the existing frontend lockfile and keep WebView dependencies out of CLI builds. One foreground job may run while a capture is inspected. Block window close during work to avoid orphaning an active recorder. Keep the console preview bounded, allow full output to a fresh file and treat addresses, local paths and session contents as private.

The initial target is Windows. A portable GUI would need native process supervision and integration checks on each additional operating system. See [desktop usage](../desktop.md).
